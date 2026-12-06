package services

import (
	"path"
	"strings"
)

// PlanFile is one plan or task markdown file an agent wrote, reduced to what the onboarding
// shows. Where such files live is not fixed: see ScanPlanFiles. The reading and linking rules
// are the same as in the VS Code extension (vscode-extension/src/planFiles.ts); both are tested
// against testdata/planfiles/cases.json.
type PlanFile struct {
	// ID is the front matter id, else PLAN-n / TASK-n from the file name, else the file name.
	ID, Title, Status string
	// Rel is the project-relative path with forward slashes.
	Rel string
	// PlanRef is the plan a task names itself (front matter planId / plan / plan_id).
	PlanRef string
	// Listed are the task ids a plan lists in its front matter.
	Listed []string
	// BodyPlan is the first PLAN-n a task's text mentions; Mentioned are the TASK-n a plan's text mentions.
	BodyPlan  string
	Mentioned []string
	stem      string
}

// PlanNode is a plan with the tasks linked to it.
type PlanNode struct {
	PlanFile
	Tasks []PlanFile
}

// PlanScan is everything ScanPlanFiles found in one project.
type PlanScan struct {
	// Plans in natural id order (PLAN-2 before PLAN-10), each with its linked tasks.
	Plans []PlanNode
	// Orphans are tasks that no plan claims.
	Orphans []PlanFile
	// Folders are the project-relative folders the files came from, sorted.
	Folders []string
}

// planFrontMatter returns the simple "key: value" pairs of a leading --- block (a list may be
// inline [a, b] or a "- item" block) and the text after it.
func planFrontMatter(text string) (map[string]string, map[string][]string, string) {
	meta, lists := map[string]string{}, map[string][]string{}
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return meta, lists, text
	}
	unquote := func(v string) string {
		v = strings.TrimSpace(v)
		if len(v) >= 2 && (v[0] == '\'' || v[0] == '"') && v[len(v)-1] == v[0] {
			v = strings.TrimSpace(v[1 : len(v)-1])
		}
		return v
	}
	key := ""
	i := 1
	for ; i < len(lines) && strings.TrimSpace(lines[i]) != "---"; i++ {
		line := lines[i]
		if t := strings.TrimLeft(line, " \t"); key != "" && t != line && strings.HasPrefix(t, "- ") {
			lists[key] = append(lists[key], unquote(t[2:]))
			continue
		}
		k, v, ok := strings.Cut(line, ":")
		if !ok || strings.TrimSpace(k) == "" || strings.ContainsAny(strings.TrimSpace(k), " \t") {
			continue
		}
		key = strings.TrimSpace(k)
		v = strings.TrimSpace(v)
		if strings.HasPrefix(v, "[") && strings.HasSuffix(v, "]") {
			for _, item := range strings.Split(v[1:len(v)-1], ",") {
				if item = unquote(item); item != "" {
					lists[key] = append(lists[key], item)
				}
			}
			continue
		}
		meta[key] = unquote(v)
	}
	if i < len(lines) {
		i++
	}
	return meta, lists, strings.Join(lines[min(i, len(lines)):], "\n")
}

// parsePlanFile reads one file; name supplies the id and title when the file has none. kind is
// "plan" or "task" when the caller knows it, "" to decide from the file (name, then front matter
// type); ok is false when it is neither.
func parsePlanFile(rel, text, kind string) (pf PlanFile, gotKind string, ok bool) {
	meta, lists, body := planFrontMatter(text)
	name := path.Base(rel)
	stem := strings.TrimSuffix(name, path.Ext(name))
	idFromName := ""
	if m := planIDInName.FindStringSubmatch(stem); m != nil {
		idFromName = strings.ToUpper(m[1])
	}
	if kind == "" {
		switch t := strings.ToLower(meta["type"]); {
		case t == "plan" || t == "task":
			kind = t
		case strings.HasPrefix(idFromName, "PLAN"):
			kind = "plan"
		case strings.HasPrefix(idFromName, "TASK"):
			kind = "task"
		case isPlanDir(path.Base(path.Dir(rel))):
			kind = "plan"
		case isTaskDir(path.Base(path.Dir(rel))):
			kind = "task"
		default:
			return PlanFile{}, "", false
		}
	}
	pf = PlanFile{Rel: rel, stem: stem}
	if pf.ID = meta["id"]; pf.ID == "" {
		if pf.ID = idFromName; pf.ID == "" {
			pf.ID = stem
		}
	}
	if pf.Title = meta["title"]; pf.Title == "" {
		if m := planHeading.FindStringSubmatch(body); m != nil {
			pf.Title = strings.TrimSpace(planTitleID.ReplaceAllString(m[1], ""))
		}
	}
	if pf.Title == "" {
		pf.Title = stem
	}
	if pf.Status = meta["status"]; pf.Status == "" {
		if m := planStatusLn.FindStringSubmatch(body); m != nil {
			pf.Status = m[1]
		}
	}
	if pf.Status == "" {
		pf.Status = "unknown"
	}
	if kind == "plan" {
		pf.Listed = lists["tasks"]
		seen := map[string]bool{}
		for _, m := range taskMention.FindAllString(body, -1) {
			if m = strings.ToUpper(m); !seen[m] {
				seen[m] = true
				pf.Mentioned = append(pf.Mentioned, m)
			}
		}
	} else {
		for _, k := range []string{"planId", "plan", "plan_id"} {
			if pf.PlanRef == "" {
				pf.PlanRef = meta[k]
			}
		}
		pf.BodyPlan = strings.ToUpper(planMention.FindString(body))
	}
	return pf, kind, true
}

// isPlanDir reports whether a folder name is one of the plan folder names.
func isPlanDir(n string) bool { n = strings.ToLower(n); return n == "plans" || n == "plan" }

// isTaskDir reports whether a folder name is one of the task folder names.
func isTaskDir(n string) bool { n = strings.ToLower(n); return n == "tasks" || n == "task" }

// normalizePlanFolders turns configured folders into clean project-relative slash paths.
func normalizePlanFolders(dirs []string) []string {
	var out []string
	for _, d := range dirs {
		d = strings.Trim(strings.ReplaceAll(strings.TrimSpace(d), "\\", "/"), "/")
		if d = path.Clean(d); d != "." && d != "" {
			out = append(out, d)
		}
	}
	return out
}
