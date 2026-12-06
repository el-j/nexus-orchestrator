// Package fs_workspace resolves configured workspace roots and verifies shared mounts.
package fs_workspace

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"io"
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
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("fs_workspace: absolute project path: %w", err)
	}
	real, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return "", fmt.Errorf("fs_workspace: resolve project: %w", err)
	}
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
			rel, relErr := filepath.Rel(realRoot, real)
			project, openErr := dir.OpenRoot(rel)
			if relErr == nil && openErr == nil {
				_ = project.Close()
				_ = dir.Close()
				return real, nil
			}
		}
		_ = dir.Close()
	}
	return "", fmt.Errorf("fs_workspace: path outside configured roots: %w", domain.ErrPathNotAllowed)
}

// OpenProject opens a project within an identity-checked workspace root.
func (m *Manager) OpenProject(path string) (*os.Root, error) {
	real, err := m.Resolve("", path)
	if err != nil {
		return nil, err
	}
	for _, r := range m.roots {
		dir, err := r.open()
		if err != nil {
			continue
		}
		realRoot, err := filepath.EvalSymlinks(r.path)
		if err == nil && within(realRoot, real) {
			rel, relErr := filepath.Rel(realRoot, real)
			if relErr == nil {
				project, openErr := dir.OpenRoot(rel)
				_ = dir.Close()
				if openErr == nil {
					return project, nil
				}
				return nil, fmt.Errorf("fs_workspace: open project: %w", openErr)
			}
		}
		_ = dir.Close()
	}
	return nil, fmt.Errorf("fs_workspace: open project outside configured roots: %w", domain.ErrPathNotAllowed)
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

// Probe compares a client-created nonce and independently verifies daemon writability.
// The client retains ownership of its nonce file and must remove it.
func (m *Manager) Probe(id, path, nonce string) error {
	r, ok := m.find(id)
	if !ok || !filepath.IsLocal(path) || len(nonce) < 32 || len(nonce) > 256 {
		return fmt.Errorf("fs_workspace: invalid probe: %w", domain.ErrPathNotAllowed)
	}
	dir, err := r.open()
	if err != nil {
		return fmt.Errorf("fs_workspace: open workspace: %w", err)
	}
	defer func() { _ = dir.Close() }()
	f, err := dir.Open(path)
	if err != nil {
		return fmt.Errorf("fs_workspace: read client nonce: %w", err)
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return fmt.Errorf("fs_workspace: client nonce must be a regular file")
	}
	data, err := io.ReadAll(io.LimitReader(f, 257))
	if err != nil {
		return fmt.Errorf("fs_workspace: read client nonce: %w", err)
	}
	if subtle.ConstantTimeCompare(data, []byte(nonce)) != 1 {
		return fmt.Errorf("fs_workspace: client nonce mismatch")
	}
	if err := checkWritable(dir); err != nil {
		return fmt.Errorf("fs_workspace: check daemon writability: %w", err)
	}
	return nil
}

// checkWritable writes, reads and removes a unique daemon-owned probe file.
func checkWritable(dir *os.Root) error {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return fmt.Errorf("fs_workspace: generate probe name: %w", err)
	}
	name := ".nexus-probe-" + hex.EncodeToString(b)
	f, err := dir.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("fs_workspace: create probe: %w", err)
	}
	_, writeErr := f.Write(b)
	closeErr := f.Close()
	if writeErr != nil {
		_ = dir.Remove(name)
		return fmt.Errorf("fs_workspace: write probe: %w", writeErr)
	}
	if closeErr != nil {
		_ = dir.Remove(name)
		return fmt.Errorf("fs_workspace: close probe: %w", closeErr)
	}
	data, readErr := dir.ReadFile(name)
	removeErr := dir.Remove(name)
	if readErr != nil {
		return fmt.Errorf("fs_workspace: read probe: %w", readErr)
	}
	if subtle.ConstantTimeCompare(data, b) != 1 {
		return fmt.Errorf("fs_workspace: probe readback mismatch")
	}
	if removeErr != nil {
		return fmt.Errorf("fs_workspace: remove probe: %w", removeErr)
	}
	return nil
}
