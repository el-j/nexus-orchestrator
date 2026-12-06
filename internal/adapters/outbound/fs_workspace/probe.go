package fs_workspace

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"nexus-orchestrator/internal/core/domain"
)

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
	data, _ := io.ReadAll(io.LimitReader(f, 257)) // a regular file that was just opened reads or yields a short nonce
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
	_, _ = rand.Read(b) // never fails
	name := ".nexus-probe-" + hex.EncodeToString(b)
	f, err := dir.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("fs_workspace: create probe: %w", err)
	}
	writeErr := writeAll(f, b)
	data, readErr := dir.ReadFile(name)
	return verifyProbe(writeErr, data, b, readErr, dir.Remove(name))
}

// writeAll writes data and closes the file, reporting both failures.
func writeAll(f io.WriteCloser, data []byte) error {
	_, writeErr := f.Write(data)
	return errors.Join(writeErr, f.Close())
}

// verifyProbe decides whether the probe file was written, came back as written and was removed.
func verifyProbe(writeErr error, got, want []byte, readErr, removeErr error) error {
	if writeErr != nil {
		return fmt.Errorf("fs_workspace: write probe: %w", writeErr)
	}
	if readErr != nil {
		return fmt.Errorf("fs_workspace: read probe: %w", readErr)
	}
	if subtle.ConstantTimeCompare(got, want) != 1 {
		return fmt.Errorf("fs_workspace: probe readback mismatch")
	}
	if removeErr != nil {
		return fmt.Errorf("fs_workspace: remove probe: %w", removeErr)
	}
	return nil
}
