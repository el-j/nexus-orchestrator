// Package fs_writer implements the FileWriter port, writing LLM-generated
// code to the local filesystem.
package fs_writer

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"nexus-orchestrator/internal/core/domain"
)

// Writer implements ports.FileWriter using the local filesystem.
type Writer struct {
	roots []*workspaceRoot
}

type workspaceRoot struct {
	path string
	info os.FileInfo
	mu   sync.Mutex
}

// New returns a new Writer.
func New() *Writer { return &Writer{} }

// NewWithRoots returns a writer restricted to workspace directories.
// An empty list retains the unrestricted New behaviour.
func NewWithRoots(roots []string) (*Writer, error) {
	w := &Writer{}
	for _, root := range roots {
		if strings.TrimSpace(root) == "" {
			return nil, fmt.Errorf("fs_writer: configure root: %w: empty root", domain.ErrPathNotAllowed)
		}
		abs, err := absPath(root)
		if err != nil {
			return nil, fmt.Errorf("fs_writer: configure root: %w", err)
		}
		real, err := evalDeepestExisting(abs)
		if err != nil {
			return nil, fmt.Errorf("fs_writer: resolve workspace root: %w", err)
		}
		// A root that does not exist yet has no identity; it is recorded when first opened.
		info, _ := os.Stat(real)
		if info != nil && !info.IsDir() {
			return nil, fmt.Errorf("fs_writer: configure root: %w: root is not a directory", domain.ErrPathNotAllowed)
		}
		w.roots = append(w.roots, &workspaceRoot{path: real, info: info})
	}
	return w, nil
}

// openConfinedProject opens directory handles from the configured root downward.
// Root-relative operations stay confined even when a symlink is swapped after
// validation. The identity check also rejects a replaced workspace root.
func (w *Writer) openConfinedProject(projectPath string) (*os.Root, string, error) {
	abs, err := absPath(projectPath)
	if err != nil {
		return nil, "", fmt.Errorf("fs_writer: absolute project: %w", err)
	}
	real, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return nil, "", fmt.Errorf("fs_writer: resolve project: %w", err)
	}
	for _, configured := range w.roots {
		if !within(configured.path, real) {
			continue
		}
		root, err := openRoot(configured.path)
		if err != nil {
			return nil, "", fmt.Errorf("fs_writer: open workspace root: %w", err)
		}
		info, err := root.Stat(".")
		configured.mu.Lock()
		if err == nil && configured.info == nil {
			configured.info = info
		}
		matches := err == nil && os.SameFile(info, configured.info)
		configured.mu.Unlock()
		if !matches {
			_ = root.Close()
			return nil, "", fmt.Errorf("fs_writer: workspace root replaced: %w", domain.ErrPathNotAllowed)
		}
		rel, _ := filepath.Rel(configured.path, real) // cannot fail: real lies within the root
		project, err := root.OpenRoot(rel)
		_ = root.Close()
		if err != nil {
			return nil, "", fmt.Errorf("fs_writer: open project: %w", err)
		}
		return project, real, nil
	}
	return nil, "", fmt.Errorf("fs_writer: project outside workspace roots: %w", domain.ErrPathNotAllowed)
}

// confinedRelative preserves in-project symlinks while ensuring every actual
// filesystem operation is performed using a directory handle.
func confinedRelative(realProject, rel string) (string, error) {
	path, err := safePath(realProject, rel)
	if err != nil {
		return "", err
	}
	// safePath resolved and checked this very path a moment ago, and the os.Root handle enforces
	// the confinement again at use; a failure here surfaces as a relative-path error.
	resolved, _ := evalDeepestExisting(path)
	return filepath.Rel(realProject, resolved)
}

// openRoot opens a workspace root directory; tests replace it to fail.
var openRoot = os.OpenRoot

// absPath makes a path absolute; tests replace it to make that fail (it only can when the working
// directory is gone, which not every operating system reports).
var absPath = filepath.Abs

// safePath resolves rel inside projectPath and returns the absolute path,
// or an error if the result escapes the project root.
func safePath(projectPath, rel string) (string, error) {
	if filepath.IsAbs(rel) {
		return "", fmt.Errorf("fs_writer: path traversal blocked: %q escapes project root", rel)
	}
	absProject, err := absPath(projectPath)
	if err != nil {
		return "", fmt.Errorf("fs_writer: abs project path: %w", err)
	}
	absResult := filepath.Join(absProject, rel) // absProject is absolute, so the result is too
	if !within(absProject, absResult) {
		return "", fmt.Errorf("fs_writer: path traversal blocked: %q escapes project root", rel)
	}
	// The lexical check cannot see symlinks: "link/x" with link -> /etc would pass
	// it but write outside the project. Resolve the deepest existing ancestor of
	// the target and require the real location to stay inside the real root.
	realProject, err := filepath.EvalSymlinks(absProject)
	if err != nil {
		return "", fmt.Errorf("fs_writer: resolve project path: %w", err)
	}
	realExisting, err := evalDeepestExisting(absResult)
	if err != nil {
		return "", fmt.Errorf("fs_writer: resolve %q: %w", rel, err)
	}
	if !within(realProject, realExisting) {
		return "", fmt.Errorf("fs_writer: path traversal blocked: %q resolves outside the project root via a symlink", rel)
	}
	return absResult, nil
}

// within reports whether path equals root or lies beneath it.
func within(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}

// evalDeepestExisting resolves symlinks in the longest existing prefix of path
// and re-appends the not-yet-existing remainder.
func evalDeepestExisting(path string) (string, error) {
	existing, rest := path, ""
	for {
		parent := filepath.Dir(existing)
		if _, err := os.Lstat(existing); err == nil || parent == existing {
			break // found it, or reached the root, which EvalSymlinks then reports on
		}
		rest = filepath.Join(filepath.Base(existing), rest)
		existing = parent
	}
	resolved, err := filepath.EvalSymlinks(existing)
	if err != nil {
		return "", err
	}
	return filepath.Join(resolved, rest), nil
}

// WriteCodeToFile writes the generated code to <projectPath>/<targetFile>,
// creating any missing parent directories automatically.
func (w *Writer) WriteCodeToFile(projectPath, targetFile, code string) error {
	if len(w.roots) > 0 {
		project, real, err := w.openConfinedProject(projectPath)
		if err != nil {
			return err
		}
		defer func() { _ = project.Close() }()
		rel, err := confinedRelative(real, targetFile)
		if err != nil {
			return err
		}
		if err := project.MkdirAll(filepath.Dir(rel), 0o750); err != nil {
			return fmt.Errorf("fs_writer: mkdir: %w", err)
		}
		if err := project.WriteFile(rel, []byte(code), 0o640); err != nil {
			return fmt.Errorf("fs_writer: write file: %w", err)
		}
		return nil
	}
	fullPath, err := safePath(projectPath, targetFile)
	if err != nil {
		return err
	}
	// 0o640: owner read/write, group read; generated code may contain credentials
	if err := os.MkdirAll(filepath.Dir(fullPath), 0o750); err != nil {
		return fmt.Errorf("fs_writer: mkdir: %w", err)
	}
	if err := os.WriteFile(fullPath, []byte(code), 0o640); err != nil {
		return fmt.Errorf("fs_writer: write file: %w", err)
	}
	return nil
}

// ReadContextFiles reads each file in <files> relative to <projectPath> and
// concatenates their content, separated by a header comment.
func (w *Writer) ReadContextFiles(projectPath string, files []string) (string, error) {
	if len(w.roots) > 0 {
		project, real, err := w.openConfinedProject(projectPath)
		if err != nil {
			return "", err
		}
		defer func() { _ = project.Close() }()
		var sb strings.Builder
		for _, f := range files {
			rel, err := confinedRelative(real, f)
			if err != nil {
				return "", err
			}
			content, err := project.ReadFile(rel)
			if err != nil {
				return "", fmt.Errorf("fs_writer: read context file %q: %w", f, err)
			}
			fmt.Fprintf(&sb, "// --- %s ---\n", f)
			sb.Write(content)
			sb.WriteString("\n")
		}
		return sb.String(), nil
	}
	var sb strings.Builder
	for _, f := range files {
		fullPath, err := safePath(projectPath, f)
		if err != nil {
			return "", err
		}
		content, err := os.ReadFile(fullPath)
		if err != nil {
			return "", fmt.Errorf("fs_writer: read context file %q: %w", f, err)
		}
		fmt.Fprintf(&sb, "// --- %s ---\n", f)
		sb.Write(content)
		sb.WriteString("\n")
	}
	return sb.String(), nil
}
