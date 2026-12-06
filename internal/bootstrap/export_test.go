package bootstrap

import (
	"context"

	"nexus-orchestrator/internal/adapters/outbound/fs_watcher"
	"nexus-orchestrator/internal/adapters/outbound/fs_writer"
)

// SetNewWatcher replaces how Start creates the workspace watcher and returns a function that restores it.
func SetNewWatcher(f func(...fs_watcher.Option) (*fs_watcher.Watcher, error)) (restore func()) {
	old := newWatcher
	newWatcher = f
	return func() { newWatcher = old }
}

// ScanLoop runs the provider scan loop on its own.
func (r *Runtime) ScanLoop(ctx context.Context) { r.scanLoop(ctx) }

// SetNewConfinedWriter replaces how the confined writer is built and returns a function that restores it.
func SetNewConfinedWriter(f func([]string) (*fs_writer.Writer, error)) (restore func()) {
	old := newConfinedWriter
	newConfinedWriter = f
	return func() { newConfinedWriter = old }
}
