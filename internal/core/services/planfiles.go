package services

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"nexus-orchestrator/internal/core/domain"
)

var (
	planIDInName = regexp.MustCompile(`(?i)^((?:PLAN|TASK)-\d+)`)
	planHeading  = regexp.MustCompile(`(?m)^#\s+(.+?)\s*$`)
	planTitleID  = regexp.MustCompile(`(?i)^(?:PLAN|TASK)-\d+\s*[—–:-]\s*`)
	planStatusLn = regexp.MustCompile(`(?im)^\s*[*_]*status[*_]*\s*:\s*[*_]*\s*([^*_\n][^\n]*?)\s*[*_]*\s*$`)
	planMention  = regexp.MustCompile(`(?i)PLAN-\d+`)
	taskMention  = regexp.MustCompile(`(?i)TASK-\d+`)
	planDoneRe   = regexp.MustCompile(`(?i)^(done|completed?|closed|merged|shipped|cancell?ed)$`)
	planActiveRe = regexp.MustCompile(`(?i)^(active|in[-_ ]?progress|doing|started|wip)$`)
	planNumEnd   = regexp.MustCompile(`(\d+)\s*$`)
)

// ScanPlanFiles finds the plan and task files of a project and links tasks to plans.
//
// Where files are searched, in this order (the first file with an id wins):
//  1. the folders named in the policy (cfg.Plans are plans, cfg.Tasks are tasks, whatever the
//     files are called),
//  2. .claude/{plans,tasks} and .nexus/{plans,tasks},
//  3. unless cfg.Discover is false: any markdown file in the project whose name is PLAN-n or
//     TASK-n, whose folder is called plans/plan or tasks/task, or whose front matter says
//     "type: plan" or "type: task". node_modules, vendor, build output and hidden folders other
//     than .claude, .nexus and .github are not searched.
//
// With cfg.Discover false and folders configured, only step 1 applies.
//
// A task belongs to the plan it names (planId / plan), else to the plan that lists it in its
// front matter, else to the plan whose name its folder carries (tasks/PLAN-2/TASK-5.md), else to
// the first plan its text mentions, else to a plan whose text mentions the task.
func ScanPlanFiles(project string, cfg *domain.PlanFilesPolicy) PlanScan {
	return scanPlanFiles(project, cfg, nil)
}

// planCollector gathers plan and task files from one project, reading through a confined root
// when there is one, and keeps a file or an id from being taken twice.
type planCollector struct {
	project      string
	root         *os.Root
	plans, tasks []PlanFile
	seen         map[string]bool // rel paths already read
	ids          map[string]bool // "kind:id" already taken
}

// read returns the text of a plan file, or false when it is missing, too big or unreadable.
func (c *planCollector) read(rel string) ([]byte, bool) {
	if c.root != nil {
		b, err := readRootPlanFile(c.root, rel)
		return b, err == nil
	}
	abs := filepath.Join(c.project, filepath.FromSlash(rel))
	if info, err := os.Stat(abs); err != nil || info.Size() > maxPlanFileBytes {
		return nil, false
	}
	b, err := os.ReadFile(abs)
	return b, err == nil
}

// add reads and parses one file as a plan or task (kind "" means "decide from its name and text").
func (c *planCollector) add(rel, kind string) {
	if c.seen[rel] {
		return
	}
	c.seen[rel] = true
	b, ok := c.read(rel)
	if !ok {
		return
	}
	pf, k, ok := parsePlanFile(rel, string(b), kind)
	if !ok || c.ids[k+":"+pf.ID] {
		return
	}
	c.ids[k+":"+pf.ID] = true
	if k == "plan" {
		c.plans = append(c.plans, pf)
	} else {
		c.tasks = append(c.tasks, pf)
	}
}

// addFolder adds every markdown file under dir as the given kind.
func (c *planCollector) addFolder(dir, kind string) {
	var files []string
	if c.root != nil {
		files = markdownUnderRoot(c.root, dir, maxPlanFolderDepth)
	} else {
		files = markdownUnder(c.project, dir, maxPlanFolderDepth)
	}
	for _, rel := range files {
		c.add(rel, kind)
	}
}

// discover adds every markdown file in the project whose name or text marks it as a plan or task.
func (c *planCollector) discover() {
	var files []string
	if c.root != nil {
		files = discoverMarkdownRoot(c.root)
	} else {
		files = discoverMarkdown(c.project)
	}
	for _, rel := range files {
		c.add(rel, "")
	}
}

// scanPlanFiles optionally reads and walks through a confined project handle.
func scanPlanFiles(project string, cfg *domain.PlanFilesPolicy, root *os.Root) PlanScan {
	var plansDirs, tasksDirs []string
	discover := true
	if cfg != nil {
		plansDirs, tasksDirs = normalizePlanFolders(cfg.Plans), normalizePlanFolders(cfg.Tasks)
		if cfg.Discover != nil {
			discover = *cfg.Discover
		}
	}
	configured := len(plansDirs)+len(tasksDirs) > 0

	c := &planCollector{project: project, root: root, seen: map[string]bool{}, ids: map[string]bool{}}
	for _, d := range plansDirs {
		c.addFolder(d, "plan")
	}
	for _, d := range tasksDirs {
		c.addFolder(d, "task")
	}
	if discover || !configured {
		for _, base := range []string{".claude", ".nexus"} {
			c.addFolder(base+"/plans", "plan")
			c.addFolder(base+"/tasks", "task")
		}
	}
	if discover {
		c.discover()
	}
	return linkPlanFiles(c.plans, c.tasks)
}

// planOrder is the number at the end of a plan id, for sorting plans in numeric order.
func planOrder(id string) int {
	if m := planNumEnd.FindStringSubmatch(id); m != nil {
		n, _ := strconv.Atoi(m[1])
		return n
	}
	return 1 << 30
}

// sortByPlanOrder sorts files by the number at the end of their id, then by id.
func sortByPlanOrder(files []PlanFile) {
	sort.SliceStable(files, func(i, j int) bool {
		a, b := planOrder(files[i].ID), planOrder(files[j].ID)
		if a != b {
			return a < b
		}
		return files[i].ID < files[j].ID
	})
}

// planIndexByRef is the index of the plan whose id or file stem is ref, or -1.
func planIndexByRef(plans []PlanFile, ref string) int {
	for i, p := range plans {
		if ref != "" && (strings.EqualFold(p.ID, ref) || strings.EqualFold(p.stem, ref)) {
			return i
		}
	}
	return -1
}

// planIndexListing is the index of the first plan whose list (Listed or Mentioned, chosen by pick) names
// the task id, or -1.
func planIndexListing(plans []PlanFile, id string, pick func(PlanFile) []string) int {
	for i, p := range plans {
		for _, l := range pick(p) {
			if strings.EqualFold(l, id) {
				return i
			}
		}
	}
	return -1
}

// planFor finds the plan a task belongs to, trying in turn: the plan it names, the plan that lists it,
// the plan its folder is named after, the plan its body links to and the plan that mentions it. -1 means
// it has none.
func planFor(plans []PlanFile, t PlanFile) int {
	candidates := []func() int{
		func() int { return planIndexByRef(plans, t.PlanRef) },
		func() int { return planIndexListing(plans, t.ID, func(p PlanFile) []string { return p.Listed }) },
		func() int { return planIndexByRef(plans, path.Base(path.Dir(t.Rel))) },
		func() int { return planIndexByRef(plans, t.BodyPlan) },
		func() int { return planIndexListing(plans, t.ID, func(p PlanFile) []string { return p.Mentioned }) },
	}
	for _, find := range candidates {
		if at := find(); at >= 0 {
			return at
		}
	}
	return -1
}

// addUnfiledTasks adds the tasks a plan lists or mentions that have no file, as tasks of unknown status.
func addUnfiledTasks(node *PlanNode, tasks []PlanFile) {
	have := map[string]bool{}
	for _, t := range node.Tasks {
		have[strings.ToUpper(t.ID)] = true
	}
	missing := append(append([]string{}, node.Listed...), node.Mentioned...)
	for _, id := range missing {
		if key := strings.ToUpper(id); !have[key] && !taskHasFile(tasks, id) {
			have[key] = true
			node.Tasks = append(node.Tasks, PlanFile{ID: id, Title: id, Status: "unknown"})
		}
	}
	sort.SliceStable(node.Tasks, func(a, b int) bool { return planOrder(node.Tasks[a].ID) < planOrder(node.Tasks[b].ID) })
}

// linkPlanFiles assigns every task to at most one plan.
func linkPlanFiles(plans, tasks []PlanFile) PlanScan {
	sortByPlanOrder(plans)
	sortByPlanOrder(tasks)
	nodes := make([]PlanNode, len(plans))
	for i, p := range plans {
		nodes[i].PlanFile = p
	}
	var orphans []PlanFile
	for _, t := range tasks {
		at := planFor(plans, t)
		if at < 0 {
			orphans = append(orphans, t)
			continue
		}
		nodes[at].Tasks = append(nodes[at].Tasks, t)
	}
	for i := range nodes {
		addUnfiledTasks(&nodes[i], tasks)
	}
	folders := map[string]bool{}
	for _, f := range append(append([]PlanFile{}, plans...), tasks...) {
		folders[path.Dir(f.Rel)] = true
	}
	var dirs []string
	for d := range folders {
		dirs = append(dirs, d)
	}
	sort.Strings(dirs)
	return PlanScan{Plans: nodes, Orphans: orphans, Folders: dirs}
}

// taskHasFile reports whether a task file with the id exists.
func taskHasFile(tasks []PlanFile, id string) bool {
	for _, t := range tasks {
		if strings.EqualFold(t.ID, id) {
			return true
		}
	}
	return false
}

// flat returns the plans and all tasks (linked or not) as plain lists.
func (s PlanScan) flat() (plans, tasks []PlanFile) {
	for _, n := range s.Plans {
		plans = append(plans, n.PlanFile)
		tasks = append(tasks, n.Tasks...)
	}
	return plans, append(tasks, s.Orphans...)
}

// activePlanFromFiles picks the plan one is working on: one marked active, else the newest that
// is not finished. ok is false when there is none.
func activePlanFromFiles(plans []PlanFile) (p PlanFile, ok bool) {
	for _, c := range plans {
		if planActiveRe.MatchString(strings.TrimSpace(c.Status)) {
			return c, true
		}
	}
	for i := len(plans) - 1; i >= 0; i-- {
		if !planDoneRe.MatchString(strings.TrimSpace(plans[i].Status)) {
			return plans[i], true
		}
	}
	return PlanFile{}, false
}

// taskFileSummary counts the task files by state, or "" when there are none.
func taskFileSummary(tasks []PlanFile) string {
	if len(tasks) == 0 {
		return ""
	}
	var done, doing int
	for _, t := range tasks {
		s := strings.TrimSpace(t.Status)
		switch {
		case planDoneRe.MatchString(s):
			done++
		case planActiveRe.MatchString(s):
			doing++
		}
	}
	return fmt.Sprintf("%d task files (%d done, %d in progress, %d to do)", len(tasks), done, doing, len(tasks)-done-doing)
}
