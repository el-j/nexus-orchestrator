package services

import "testing"

// A file's own id beats the name of its folder: TASK-1 inside plans/ is a task, PLAN-1 inside
// tasks/ is a plan. The front-matter type beats both.
func TestPlanKindOf_Precedence(t *testing.T) {
	cases := []struct {
		name, rel, metaType, id, want string
		ok                            bool
	}{
		{"front matter type wins", "plans/TASK-1.md", "plan", "TASK-1", "plan", true},
		{"PLAN id in a tasks folder", "tasks/PLAN-1.md", "", "PLAN-1", "plan", true},
		{"TASK id in a plans folder", "plans/TASK-1.md", "", "TASK-1", "task", true},
		{"plans folder", "docs/plans/auth.md", "", "", "plan", true},
		{"task folder", "docs/task/auth.md", "", "", "task", true},
		{"nothing says", "docs/auth.md", "", "", "", false},
	}
	for _, c := range cases {
		got, ok := planKindOf(c.rel, c.metaType, c.id)
		if got != c.want || ok != c.ok {
			t.Errorf("%s: planKindOf(%q, %q, %q) = %q, %v; want %q, %v", c.name, c.rel, c.metaType, c.id, got, ok, c.want, c.ok)
		}
	}
}
