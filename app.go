package main

import (
	"context"
	"fmt"

	"nexus-orchestrator/internal/adapters/outbound/fs_watcher"
	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

// App is the Wails application struct. Its exported methods are bound to the
// JavaScript frontend.
type App struct {
	orchestrator ports.Orchestrator
	brainSvc     ports.BrainService
	httpAddr     string
	activitySvc  activityQuerier
	fsWatcher    *fs_watcher.Watcher
	capabilities ports.CapabilityReporter
}

// NewApp creates a new App instance.
func NewApp(orch ports.Orchestrator, httpAddr string) *App {
	return &App{orchestrator: orch, httpAddr: httpAddr}
}

// GetServerAddr returns the base HTTP URL of the embedded API server so the
// frontend can derive EventSource and fetch URLs without hardcoding the port.
func (a *App) GetServerAddr() string {
	return "http://" + a.httpAddr
}

// SubmitTask forwards a task from the frontend to the orchestrator.
func (a *App) SubmitTask(task domain.Task) (string, error) {
	return a.orchestrator.SubmitTask(task)
}

// GetTask retrieves a specific task by ID.
func (a *App) GetTask(id string) (domain.Task, error) {
	t, err := a.orchestrator.GetTask(id)
	if err != nil {
		return t, err
	}
	t.ComputeDuration()
	return t, nil
}

// GetQueue returns all pending tasks for the dashboard.
func (a *App) GetQueue() ([]domain.Task, error) {
	tasks, err := a.orchestrator.GetQueue()
	if err != nil {
		return nil, err
	}
	for i := range tasks {
		tasks[i].ComputeDuration()
	}
	return tasks, nil
}

// GetAllTasks returns every task regardless of status.
func (a *App) GetAllTasks() ([]domain.Task, error) {
	tasks, err := a.orchestrator.GetAllTasks()
	if err != nil {
		return nil, err
	}
	for i := range tasks {
		tasks[i].ComputeDuration()
	}
	return tasks, nil
}

// GetProviders returns the status of all registered LLM backends.
func (a *App) GetProviders() ([]ports.ProviderInfo, error) {
	return a.orchestrator.GetProviders()
}

// CancelTask cancels a queued task.
func (a *App) CancelTask(id string) error {
	return a.orchestrator.CancelTask(id)
}

// RegisterCloudProvider adds a new LLM backend from the UI.
func (a *App) RegisterCloudProvider(cfg domain.ProviderConfig) error {
	return a.orchestrator.RegisterCloudProvider(cfg)
}

// RemoveProvider deregisters the named LLM backend.
func (a *App) RemoveProvider(name string) error {
	return a.orchestrator.RemoveProvider(name)
}

// GetProviderModels returns the model catalogue of the named provider.
func (a *App) GetProviderModels(providerName string) ([]string, error) {
	return a.orchestrator.GetProviderModels(providerName)
}

// AddProviderConfig persists a new provider configuration and registers its adapter.
func (a *App) AddProviderConfig(cfg domain.ProviderConfig) (domain.ProviderConfig, error) {
	return a.orchestrator.AddProviderConfig(context.Background(), cfg)
}

// ListProviderConfigs returns all persisted provider configuration records.
func (a *App) ListProviderConfigs() ([]domain.ProviderConfig, error) {
	return a.orchestrator.ListProviderConfigs(context.Background())
}

// UpdateProviderConfig overwrites an existing provider configuration.
func (a *App) UpdateProviderConfig(cfg domain.ProviderConfig) (domain.ProviderConfig, error) {
	return a.orchestrator.UpdateProviderConfig(context.Background(), cfg)
}

// RemoveProviderConfig deletes a persisted provider configuration by ID.
func (a *App) RemoveProviderConfig(id string) error {
	return a.orchestrator.RemoveProviderConfig(context.Background(), id)
}

// GetDiscoveredProviders returns system-detected AI tools (not yet promoted).
// The frontend calls this to populate the Discovery panel.
func (a *App) GetDiscoveredProviders() ([]domain.DiscoveredProvider, error) {
	return a.orchestrator.GetDiscoveredProviders()
}

// TriggerScan requests an immediate system scan for AI providers.
func (a *App) TriggerScan() error {
	_, err := a.orchestrator.TriggerScan(context.Background())
	return err
}

// CreateDraft creates a task idea (DRAFT status) without entering the execution queue.
func (a *App) CreateDraft(task domain.Task) (string, error) {
	return a.orchestrator.CreateDraft(task)
}

// GetBacklog returns DRAFT and BACKLOG tasks for the given project path.
func (a *App) GetBacklog(projectPath string) ([]domain.Task, error) {
	tasks, err := a.orchestrator.GetBacklog(projectPath)
	if err != nil {
		return nil, err
	}
	for i := range tasks {
		tasks[i].ComputeDuration()
	}
	return tasks, nil
}

// PromoteTask transitions a DRAFT or BACKLOG task to QUEUED and enqueues it for execution.
func (a *App) PromoteTask(id string) (ports.PromoteResult, error) {
	return a.orchestrator.PromoteTask(id)
}

// UpdateTask updates mutable fields on an existing task.
func (a *App) UpdateTask(id string, updates domain.Task) (domain.Task, error) {
	t, err := a.orchestrator.UpdateTask(id, updates)
	if err != nil {
		return t, err
	}
	t.ComputeDuration()
	return t, nil
}

// withFsWatcher injects a filesystem watcher into the App.
func (a *App) withFsWatcher(w *fs_watcher.Watcher) *App {
	a.fsWatcher = w
	return a
}

// WatchWorkspace registers a workspace directory to be actively monitored for file changes.
func (a *App) WatchWorkspace(projectPath string) error {
	if a.fsWatcher == nil {
		return fmt.Errorf("filesystem watcher not available")
	}
	return a.fsWatcher.Watch(projectPath)
}

// UnwatchWorkspace unregisters a workspace directory from active file monitoring.
func (a *App) UnwatchWorkspace(projectPath string) error {
	if a.fsWatcher == nil {
		return fmt.Errorf("filesystem watcher not available")
	}
	return a.fsWatcher.Unwatch(projectPath)
}

// GetRuntimeConfig returns the current effective runtime configuration.
func (a *App) GetRuntimeConfig() (domain.RuntimeConfig, error) {
	cfg, err := a.orchestrator.GetRuntimeConfig(context.Background())
	if err != nil {
		return domain.RuntimeConfig{}, fmt.Errorf("app: get runtime config: %w", err)
	}
	return cfg, nil
}

// UpdateRuntimeConfig applies a partial update to the runtime configuration.
func (a *App) UpdateRuntimeConfig(update domain.RuntimeConfigUpdate) (domain.RuntimeConfig, error) {
	cfg, err := a.orchestrator.UpdateRuntimeConfig(context.Background(), update)
	if err != nil {
		return domain.RuntimeConfig{}, fmt.Errorf("app: update runtime config: %w", err)
	}
	return cfg, nil
}
