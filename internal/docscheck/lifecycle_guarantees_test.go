package docscheck

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// Every guarantee on docs/task-lifecycle.md is asserted by a test that carries "// guarantee: <id>", and
// every such marker names a guarantee that is on the page. A guarantee cannot be written down without a
// test, and a test cannot claim a guarantee the page does not make.
func TestEveryLifecycleGuaranteeHasATestAndEveryMarkerAGuarantee(t *testing.T) {
	page := read(t, "docs/task-lifecycle.md") + read(t, "docs/execution-policy.md") + read(t, "docs/project-identity.md") + read(t, "docs/knowledge-lifecycle.md") + read(t, "docs/artifact-handoff.md") + read(t, "docs/provider-routing.md") + read(t, "docs/router-vs-daemon.md") + read(t, "docs/provider-security.md") + read(t, "docs/headless-image.md") + read(t, "docs/deployment-security.md") + read(t, "docs/scoped-access.md") + read(t, "docs/backup-restore.md") + read(t, "docs/observability.md") + read(t, "docs/rollout-safety.md") + read(t, "docs/va-integration-proof.md")

	documented := map[string]bool{}
	for _, m := range regexp.MustCompile(`(?m)^\| \*\*([A-Z]+\d+)\*\*\s*\|`).FindAllStringSubmatch(page, -1) {
		documented[m[1]] = true
	}
	if len(documented) < 20 {
		t.Fatalf("found only %d guarantees on the page", len(documented))
	}

	marked := map[string][]string{}
	marker := regexp.MustCompile(`(?m)^// guarantee: ([A-Z]+\d+)\s*$`)
	for _, dir := range []string{"internal", "cmd"} {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, "_test.go") {
				return err
			}
			b, readErr := os.ReadFile(path)
			if readErr != nil {
				return readErr
			}
			for _, m := range marker.FindAllStringSubmatch(string(b), -1) {
				rel, _ := filepath.Rel(root, path)
				marked[m[1]] = append(marked[m[1]], rel)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}

	var missing, unknown []string
	for id := range documented {
		if len(marked[id]) == 0 {
			missing = append(missing, id)
		}
	}
	for id, files := range marked {
		if !documented[id] {
			unknown = append(unknown, id+" ("+files[0]+")")
		}
	}
	sort.Strings(missing)
	sort.Strings(unknown)
	if len(missing) > 0 {
		t.Errorf("guarantees on docs/task-lifecycle.md without a test marked \"// guarantee: <id>\": %v", missing)
	}
	if len(unknown) > 0 {
		t.Errorf("tests marked with a guarantee that is not on docs/task-lifecycle.md: %v", unknown)
	}
}
