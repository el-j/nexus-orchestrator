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

// unquoteFM trims a front-matter value and removes one pair of matching quotes around it.
func unquoteFM(v string) string {
	v = strings.TrimSpace(v)
	if len(v) >= 2 && (v[0] == '\'' || v[0] == '"') && v[len(v)-1] == v[0] {
		v = strings.TrimSpace(v[1 : len(v)-1])
	}
	return v
}

// frontMatterLine records one front-matter line in meta or lists. key is the last key seen, which a
// "- item" line extends; the key in effect after the line is returned.
func frontMatterLine(line, key string, meta map[string]string, lists map[string][]string) string {
	if t := strings.TrimLeft(line, " \t"); key != "" && t != line && strings.HasPrefix(t, "- ") {
		lists[key] = append(lists[key], unquoteFM(t[2:]))
		return key
	}
	k, v, ok := strings.Cut(line, ":")
	if !ok || strings.TrimSpace(k) == "" || strings.ContainsAny(strings.TrimSpace(k), " \t") {
		return key
	}
	key = strings.TrimSpace(k)
	v = strings.TrimSpace(v)
	if strings.HasPrefix(v, "[") && strings.HasSuffix(v, "]") {
		for _, item := range strings.Split(v[1:len(v)-1], ",") {
			if item = unquoteFM(item); item != "" {
				lists[key] = append(lists[key], item)
			}
		}
		return key
	}
	meta[key] = unquoteFM(v)
	return key
}

// planFrontMatter returns the simple "key: value" pairs of a leading --- block (a list may be
// inline [a, b] or a "- item" block) and the text after it.
func planFrontMatter(text string) (map[string]string, map[string][]string, string) {
	meta, lists := map[string]string{}, map[string][]string{}
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return meta, lists, text
	}
	key := ""
	i := 1
	for ; i < len(lines) && strings.TrimSpace(lines[i]) != "---"; i++ {
		key = frontMatterLine(lines[i], key, meta, lists)
	}
	if i < len(lines) {
		i++
	}
	return meta, lists, strings.Join(lines[min(i, len(lines)):], "\n")
}

// planKindOf decides whether a file is a plan or a task when the caller did not say: the front-matter
// type first, then an id that starts with PLAN or TASK, then the name of its folder.
func planKindOf(rel, metaType, idFromName string) (string, bool) {
	dir := path.Base(path.Dir(rel))
	switch t := strings.ToLower(metaType); {
	case t == "plan" || t == "task":
		return t, true
	case strings.HasPrefix(idFromName, "PLAN"):
		return "plan", true
	case strings.HasPrefix(idFromName, "TASK"):
		return "task", true
	case isPlanDir(dir):
		return "plan", true
	case isTaskDir(dir):
		return "task", true
	}
	return "", false
}

// firstNonEmpty returns the first argument that is not empty, or "".
func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

// planTitleOf is the front-matter title, else the first heading (without its id), else the file stem.
func planTitleOf(meta map[string]string, body, stem string) string {
	title := meta["title"]
	if title == "" {
		if m := planHeading.FindStringSubmatch(body); m != nil {
			title = strings.TrimSpace(planTitleID.ReplaceAllString(m[1], ""))
		}
	}
	return firstNonEmpty(title, stem)
}

// planStatusOf is the front-matter status, else a "Status:" line in the body, else "unknown".
func planStatusOf(meta map[string]string, body string) string {
	status := meta["status"]
	if status == "" {
		if m := planStatusLn.FindStringSubmatch(body); m != nil {
			status = m[1]
		}
	}
	return firstNonEmpty(status, "unknown")
}

// linkFields fills the fields that tie a file to the others: the tasks a plan lists and mentions, or
// the plan a task names or mentions.
func linkFields(pf *PlanFile, kind string, meta map[string]string, lists map[string][]string, body string) {
	if kind == "plan" {
		pf.Listed = lists["tasks"]
		seen := map[string]bool{}
		for _, m := range taskMention.FindAllString(body, -1) {
			if m = strings.ToUpper(m); !seen[m] {
				seen[m] = true
				pf.Mentioned = append(pf.Mentioned, m)
			}
		}
		return
	}
	pf.PlanRef = firstNonEmpty(meta["planId"], meta["plan"], meta["plan_id"])
	pf.BodyPlan = strings.ToUpper(planMention.FindString(body))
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
		if kind, ok = planKindOf(rel, meta["type"], idFromName); !ok {
			return PlanFile{}, "", false
		}
	}
	pf = PlanFile{
		Rel:    rel,
		stem:   stem,
		ID:     firstNonEmpty(meta["id"], idFromName, stem),
		Title:  planTitleOf(meta, body, stem),
		Status: planStatusOf(meta, body),
	}
	linkFields(&pf, kind, meta, lists, body)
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
