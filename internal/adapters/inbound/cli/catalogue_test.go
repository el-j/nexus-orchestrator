package cli

import "testing"

func TestCatalogue_ListsTheCommandsOfEveryBinary(t *testing.T) {
	list := Catalogue()
	have := map[string]CommandInfo{}
	for _, c := range list {
		have[c.Binary+" "+c.Command] = c
		if c.Summary == "" && c.Command != "" {
			t.Errorf("%s %s has no summary", c.Binary, c.Command)
		}
		if c.Command == "help" || c.Command == "completion" {
			t.Errorf("%s: the commands cobra adds itself are left out, got %q", c.Binary, c.Command)
		}
	}
	for _, want := range []string{"nexus-cli ", "nexus-cli queue", "nexus-brain ", "nexus-router ", "nexus-runner ", "nexus-runner verify"} {
		if _, ok := have[want]; !ok {
			t.Errorf("catalogue lacks %q", want)
		}
	}
	verify := have["nexus-runner verify"]
	found := false
	for _, f := range verify.Flags {
		found = found || f == "policy"
	}
	if !found {
		t.Errorf("flags of runner verify = %v, want policy among them", verify.Flags)
	}
	for i := 1; i < len(list); i++ {
		a, b := list[i-1], list[i]
		if a.Binary > b.Binary || (a.Binary == b.Binary && a.Command > b.Command) {
			t.Fatalf("catalogue must be sorted, %v before %v", a, b)
		}
	}
}
