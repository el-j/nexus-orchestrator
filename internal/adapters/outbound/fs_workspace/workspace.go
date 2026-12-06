// Package fs_workspace resolves configured workspace roots and verifies shared mounts.
package fs_workspace

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"nexus-orchestrator/internal/core/domain"
)

type root struct {
	path string
	id   string
	mu   sync.Mutex
	info os.FileInfo
}

// Manager is an immutable list of configured roots.
type Manager struct {
	roots []*root
}

// New constructs a manager. Roots may not exist yet, but must be absolute.
func New(paths []string) (*Manager, error) {
	m := &Manager{}
	for _, path := range paths {
		if !filepath.IsAbs(path) {
			return nil, fmt.Errorf("fs_workspace: configure root %q: %w", path, domain.ErrPathNotAllowed)
		}
		path = filepath.Clean(path)
		sum := sha256.Sum256([]byte("nexus-workspace-v1\x00" + path))
		info, err := os.Stat(path)
		if err != nil && !os.IsNotExist(err) {
			return nil, fmt.Errorf("fs_workspace: stat root: %w", err)
		}
		if info != nil && !info.IsDir() {
			return nil, fmt.Errorf("fs_workspace: root is not a directory: %w", domain.ErrPathNotAllowed)
		}
		m.roots = append(m.roots, &root{path: path, id: hex.EncodeToString(sum[:]), info: info})
	}
	return m, nil
}

// absPath makes a path absolute; tests replace it to fail.
var absPath = filepath.Abs

// within reports whether path is equal to or below root.
func within(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}

// find looks up a configured workspace by ID.
func (m *Manager) find(id string) (*root, bool) {
	for _, r := range m.roots {
		if r.id == id {
			return r, true
		}
	}
	return nil, false
}

// open verifies the workspace identity before returning a rooted handle.
func (r *root) open() (*os.Root, error) {
	dir, err := os.OpenRoot(r.path)
	if err != nil {
		return nil, fmt.Errorf("fs_workspace: open workspace root: %w", err)
	}
	info, err := dir.Stat(".")
	r.mu.Lock()
	if err == nil && r.info == nil {
		r.info = info
	}
	matches := err == nil && os.SameFile(info, r.info)
	r.mu.Unlock()
	if !matches {
		_ = dir.Close()
		return nil, fmt.Errorf("fs_workspace: workspace root replaced: %w", domain.ErrPathNotAllowed)
	}
	return dir, nil
}

// Resolve maps an optional root ID and project path to a canonical directory.
func (m *Manager) Resolve(id, path string) (string, error) {
	if id != "" {
		r, ok := m.find(id)
		if !ok || filepath.IsAbs(path) || !filepath.IsLocal(path) {
			return "", fmt.Errorf("fs_workspace: resolve workspace path: %w", domain.ErrPathNotAllowed)
		}
		path = filepath.Join(r.path, path)
	} else if path == "" {
		return "", fmt.Errorf("fs_workspace: empty project path: %w", domain.ErrPathNotAllowed)
	}
	abs, err := absPath(path)
	if err != nil {
		return "", fmt.Errorf("fs_workspace: absolute project path: %w", err)
	}
	real, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return "", fmt.Errorf("fs_workspace: resolve project: %w", err)
	}
	project, err := m.locate(id, real)
	if err != nil {
		return "", err
	}
	_ = project.Close()
	return real, nil
}

// locate opens the directory real through the first identity-checked root that contains it; a
// non-empty id restricts the search to that workspace.
func (m *Manager) locate(id, real string) (*os.Root, error) {
	for _, r := range m.roots {
		if id != "" && r.id != id {
			continue
		}
		dir, err := r.open()
		if err != nil {
			continue
		}
		realRoot, err := filepath.EvalSymlinks(r.path)
		if err == nil && within(realRoot, real) {
			rel, _ := filepath.Rel(realRoot, real) // cannot fail: real lies within realRoot
			project, openErr := dir.OpenRoot(rel)
			_ = dir.Close()
			if openErr == nil {
				return project, nil
			}
			continue
		}
		_ = dir.Close()
	}
	return nil, fmt.Errorf("fs_workspace: path outside configured roots: %w", domain.ErrPathNotAllowed)
}

// OpenProject opens a project within an identity-checked workspace root.
func (m *Manager) OpenProject(path string) (*os.Root, error) {
	real, err := m.Resolve("", path)
	if err != nil {
		return nil, err
	}
	return m.locate("", real)
}

// List returns root existence and actual daemon writability.
func (m *Manager) List() []domain.Workspace {
	result := make([]domain.Workspace, 0, len(m.roots))
	for _, r := range m.roots {
		item := domain.Workspace{WorkspaceID: r.id, Path: r.path}
		if info, err := os.Stat(r.path); err == nil && info.IsDir() {
			item.Exists = true
		}
		dir, err := r.open()
		if err == nil {
			item.Writable = checkWritable(dir) == nil
			_ = dir.Close()
		}
		result = append(result, item)
	}
	return result
}

// ValidateChild checks a relative file path, including any existing symlinks.
func (m *Manager) ValidateChild(project, path string) error {
	if !filepath.IsLocal(path) {
		return fmt.Errorf("fs_workspace: invalid child path: %w", domain.ErrPathNotAllowed)
	}
	realProject, err := m.Resolve("", project)
	if err != nil {
		return err
	}
	p := filepath.Join(realProject, path)
	for {
		_, err := os.Lstat(p)
		if err == nil {
			break
		}
		if !os.IsNotExist(err) || filepath.Dir(p) == p {
			return fmt.Errorf("fs_workspace: inspect child: %w", err)
		}
		p = filepath.Dir(p)
	}
	resolved, err := filepath.EvalSymlinks(p)
	if err != nil {
		return fmt.Errorf("fs_workspace: resolve child: %w", err)
	}
	if !within(realProject, resolved) {
		return fmt.Errorf("fs_workspace: child outside project: %w", domain.ErrPathNotAllowed)
	}
	return nil
}
