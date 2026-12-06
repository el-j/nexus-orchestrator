package services

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"

	"github.com/google/uuid"
)

const (
	defaultAutoMaxTasks     = 10
	hardAutoMaxTasks        = 25
	defaultAutoMaxTurns     = 8
	defaultAutoRepairLimit  = 2
	defaultAutoPollInterval = 150 * time.Millisecond
)

// ErrAutoModeActive is returned when a project already has an active Auto-Mode run.
var ErrAutoModeActive = errors.New("auto-mode is already active for this project")

// autoPollInterval is a test seam for how often Auto-Mode checks task settlement.
var autoPollInterval = defaultAutoPollInterval

// autoRunState holds the mutable state and cancellation handle of one Auto-Mode run.
type autoRunState struct {
	mu     sync.Mutex
	run    domain.AutoModeRun
	ctx    context.Context
	cancel context.CancelFunc
}

// snapshot returns a deep-enough copy of the run state safe to return to callers.
// TaskIDs is always a non-nil slice so JSON marshalling emits [] instead of null.
func (s *autoRunState) snapshot() domain.AutoModeRun {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := s.run
	cp.TaskIDs = make([]string, len(s.run.TaskIDs))
	copy(cp.TaskIDs, s.run.TaskIDs)
	return cp
}

// update mutates the run under lock and bumps UpdatedAt.
func (s *autoRunState) update(fn func(*domain.AutoModeRun)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	fn(&s.run)
	s.run.UpdatedAt = time.Now()
	if s.run.Phase.IsTerminal() && s.run.FinishedAt.IsZero() {
		s.run.FinishedAt = s.run.UpdatedAt
	}
}

// StartAutoMode launches an autonomous end-to-end loop (Brain sync -> Plan -> Execute -> Verify/Repair -> Learn)
// for req.ProjectPath and returns the initial run snapshot.
func (o *OrchestratorService) StartAutoMode(_ context.Context, req domain.AutoModeRequest) (domain.AutoModeRun, error) {
	if err := o.validateWorkspaceTask(domain.Task{ProjectPath: req.ProjectPath}); err != nil {
		return domain.AutoModeRun{}, fmt.Errorf("automode: validate workspace: %w", err)
	}
	proj := strings.TrimSpace(req.ProjectPath)
	if proj == "" {
		return domain.AutoModeRun{}, fmt.Errorf("automode: projectPath is required")
	}
	proj = filepath.Clean(proj)
	req.ProjectPath = proj
	if req.MaxTasks <= 0 {
		req.MaxTasks = defaultAutoMaxTasks
	} else if req.MaxTasks > hardAutoMaxTasks {
		req.MaxTasks = hardAutoMaxTasks
	}
	if req.MaxAgentTurns <= 0 {
		req.MaxAgentTurns = defaultAutoMaxTurns
	}
	if req.MaxRepairAttempts <= 0 {
		req.MaxRepairAttempts = defaultAutoRepairLimit
	}

	o.autoMu.Lock()
	if o.autoRuns == nil {
		o.autoRuns = make(map[string]*autoRunState)
	}
	for _, existing := range o.autoRuns {
		snap := existing.snapshot()
		if snap.ProjectPath == proj && !snap.Phase.IsTerminal() {
			o.autoMu.Unlock()
			return domain.AutoModeRun{}, fmt.Errorf("automode: %w (%s)", ErrAutoModeActive, snap.ID)
		}
	}
	now := time.Now()
	ctx, cancel := context.WithCancel(o.baseCtx)
	state := &autoRunState{
		ctx:    ctx,
		cancel: cancel,
		run: domain.AutoModeRun{
			ID:          uuid.NewString(),
			ProjectPath: proj,
			Goal:        strings.TrimSpace(req.Goal),
			Playbook:    req.Playbook,
			ReviewPanel: req.ReviewPanel,
			Phase:       domain.AutoPhaseSyncing,
			TaskIDs:     []string{},
			StartedAt:   now,
			UpdatedAt:   now,
		},
	}
	o.autoRuns[state.run.ID] = state
	o.autoMu.Unlock()

	o.workerWg.Add(1)
	go func() {
		defer o.workerWg.Done()
		defer cancel()
		o.runAutoMode(state, req)
	}()

	return state.snapshot(), nil
}

// GetAutoModeRun returns the current snapshot of the auto-mode run with id.
func (o *OrchestratorService) GetAutoModeRun(id string) (domain.AutoModeRun, error) {
	o.autoMu.Lock()
	state, ok := o.autoRuns[id]
	o.autoMu.Unlock()
	if !ok {
		return domain.AutoModeRun{}, fmt.Errorf("automode: %w", domain.ErrNotFound)
	}
	return state.snapshot(), nil
}

// ListAutoModeRuns returns all recorded auto-mode runs (newest first), optionally filtered by projectPath.
func (o *OrchestratorService) ListAutoModeRuns(projectPath string) []domain.AutoModeRun {
	filter := ""
	if strings.TrimSpace(projectPath) != "" {
		filter = filepath.Clean(projectPath)
	}
	o.autoMu.Lock()
	out := make([]domain.AutoModeRun, 0, len(o.autoRuns))
	for _, s := range o.autoRuns {
		snap := s.snapshot()
		if filter != "" && snap.ProjectPath != filter {
			continue
		}
		out = append(out, snap)
	}
	o.autoMu.Unlock()
	sort.Slice(out, func(i, j int) bool { return out[i].StartedAt.After(out[j].StartedAt) })
	return out
}

// StopAutoMode cancels an active auto-mode run and its non-terminal tasks.
func (o *OrchestratorService) StopAutoMode(id string) error {
	o.autoMu.Lock()
	state, ok := o.autoRuns[id]
	o.autoMu.Unlock()
	if !ok {
		return fmt.Errorf("automode: %w", domain.ErrNotFound)
	}
	state.cancel()
	snap := state.snapshot()
	for _, tid := range snap.TaskIDs {
		_ = o.CancelTask(tid)
	}
	state.update(func(r *domain.AutoModeRun) {
		if !r.Phase.IsTerminal() {
			r.Phase = domain.AutoPhaseStopped
			r.Summary = "Stopped by user"
		}
	})
	return nil
}

// Compile-time check that OrchestratorService implements ports.AutoModeManager.
var _ ports.AutoModeManager = (*OrchestratorService)(nil)
