package docscheck

import (
	"encoding/json"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// docs/ui-inventory.md classifies every UI function. This keeps it complete: every view and component of the
// browser UI, every desktop method and every extension command must be named in it, so a function added to
// a surface cannot go unclassified.
func TestUIInventoryNamesEveryViewComponentDesktopMethodAndExtensionCommand(t *testing.T) {
	page := read(t, "docs/ui-inventory.md")
	var missing []string
	need := func(kind, name string) {
		if !strings.Contains(page, "`"+name+"`") {
			missing = append(missing, kind+" "+name)
		}
	}

	for _, dir := range []string{"frontend/src/views", "frontend/src/components"} {
		files, err := filepath.Glob(filepath.Join(root, dir, "*.vue"))
		if err != nil {
			t.Fatal(err)
		}
		if len(files) == 0 {
			t.Fatalf("no components found in %s", dir)
		}
		for _, f := range files {
			need("component", strings.TrimSuffix(filepath.Base(f), ".vue"))
		}
	}

	method := regexp.MustCompile(`(?m)^func \(a \*App\) ([A-Z]\w*)\(`)
	for _, m := range method.FindAllStringSubmatch(readGlob(t, "app*.go"), -1) {
		need("desktop method", m[1])
	}

	var pkg struct {
		Contributes struct {
			Commands []struct {
				Command string `json:"command"`
			} `json:"commands"`
		} `json:"contributes"`
	}
	if err := json.Unmarshal([]byte(read(t, "vscode-extension/package.json")), &pkg); err != nil {
		t.Fatal(err)
	}
	for _, c := range pkg.Contributes.Commands {
		need("extension command", c.Command)
	}

	if len(missing) > 0 {
		t.Errorf("functions missing from docs/ui-inventory.md: %v", missing)
	}
}
