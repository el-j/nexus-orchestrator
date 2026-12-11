// Package contract builds the published service contract of the daemon from the code itself: the REST
// operations and their payloads, the MCP tools, and the commands of the CLIs, the desktop app and the
// editor extension. The files in docs/contract/ are its output; a test fails when they differ from what
// the code says, so the contract cannot drift.
package contract

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"nexus-orchestrator/internal/adapters/inbound/cli"
	"nexus-orchestrator/internal/adapters/inbound/httpapi"
	"nexus-orchestrator/internal/adapters/inbound/mcp"
)

// marshalIndent encodes a document; a test replaces it to exercise the failure path.
var marshalIndent = json.MarshalIndent

// Dir is where the generated files live, relative to the repository root.
const Dir = "docs/contract"

// Files maps a path below Dir to its content.
type Files map[string][]byte

// Build generates every contract file for the repository at root.
func Build(root string) (Files, error) {
	wails, err := wailsMethods(root)
	if err != nil {
		return nil, err
	}
	commands, err := extensionCommands(root)
	if err != nil {
		return nil, err
	}
	docs := map[string]any{
		"openapi.json": httpapi.OpenAPI(),
		"mcp-tools.json": map[string]any{
			"contractVersion": httpapi.ContractVersion,
			"endpoints":       mcp.Endpoints(),
			"tools":           mcp.Catalogue(),
		},
		"surfaces.json": map[string]any{
			"contractVersion": httpapi.ContractVersion,
			"cli":             cli.Catalogue(),
			"desktopBindings": wails,
			"editorCommands":  commands,
		},
	}
	out := Files{}
	for name, doc := range docs {
		b, err := marshalIndent(doc, "", "  ")
		if err != nil {
			return nil, fmt.Errorf("contract: encode %s: %w", name, err)
		}
		out[name] = append(b, '\n')
	}
	return out, nil
}

// Write generates the contract files and writes them under root/Dir.
func Write(root string) error {
	files, err := Build(root)
	if err != nil {
		return err
	}
	dir := filepath.Join(root, Dir)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return fmt.Errorf("contract: %w", err)
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), content, 0o644); err != nil { //nolint:gosec // published documentation, world-readable on purpose
			return fmt.Errorf("contract: %w", err)
		}
	}
	return nil
}

// Stale returns the names of the committed contract files that differ from what the code generates, or
// are missing.
func Stale(root string) ([]string, error) {
	files, err := Build(root)
	if err != nil {
		return nil, err
	}
	var stale []string
	for name, want := range files {
		got, err := os.ReadFile(filepath.Join(root, Dir, name))
		if err != nil || !bytes.Equal(got, want) {
			stale = append(stale, name)
		}
	}
	sort.Strings(stale)
	return stale, nil
}

// Binding is one method the desktop app exposes to its frontend.
type Binding struct {
	Name    string `json:"name"`
	Summary string `json:"summary"`
}

// wailsMethods lists the exported methods of the desktop app's App type (root app*.go files).
func wailsMethods(root string) ([]Binding, error) {
	paths, err := filepath.Glob(filepath.Join(root, "app*.go"))
	if err != nil || len(paths) == 0 {
		return nil, fmt.Errorf("contract: no desktop app sources in %s", root)
	}
	var out []Binding
	fset := token.NewFileSet()
	for _, p := range paths {
		if strings.HasSuffix(p, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, p, nil, parser.ParseComments)
		if err != nil {
			return nil, fmt.Errorf("contract: %w", err)
		}
		for _, d := range f.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Recv == nil || !fn.Name.IsExported() || !receiverIsApp(fn) {
				continue
			}
			out = append(out, Binding{Name: fn.Name.Name, Summary: firstSentence(fn.Doc)})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// receiverIsApp reports whether the method belongs to *App.
func receiverIsApp(fn *ast.FuncDecl) bool {
	star, ok := fn.Recv.List[0].Type.(*ast.StarExpr)
	if !ok {
		return false
	}
	id, ok := star.X.(*ast.Ident)
	return ok && id.Name == "App"
}

// firstSentence returns the first line of a doc comment without the leading method name.
func firstSentence(doc *ast.CommentGroup) string {
	if doc == nil {
		return ""
	}
	line, _, _ := strings.Cut(strings.TrimSpace(doc.Text()), "\n")
	return line
}

// Command is one command the editor extension contributes.
type Command struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

// extensionCommands lists the commands in the editor extension's manifest.
func extensionCommands(root string) ([]Command, error) {
	b, err := os.ReadFile(filepath.Join(root, "vscode-extension", "package.json"))
	if err != nil {
		return nil, fmt.Errorf("contract: %w", err)
	}
	var pkg struct {
		Contributes struct {
			Commands []struct {
				Command string `json:"command"`
				Title   string `json:"title"`
			} `json:"commands"`
		} `json:"contributes"`
	}
	if err := json.Unmarshal(b, &pkg); err != nil {
		return nil, fmt.Errorf("contract: extension manifest: %w", err)
	}
	out := make([]Command, 0, len(pkg.Contributes.Commands))
	for _, c := range pkg.Contributes.Commands {
		out = append(out, Command{ID: c.Command, Title: c.Title})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}
