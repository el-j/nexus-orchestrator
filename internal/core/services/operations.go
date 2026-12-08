package services

import (
	"context"
	"sort"
	"strings"
	"time"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

// maxReasonLen caps the failure reason an operations report carries.
const maxReasonLen = 160

// opsTaskSource lists every task.
type opsTaskSource interface {
	GetAllTasks() ([]domain.Task, error)
}

// opsProviderSource lists the providers and their liveness.
type opsProviderSource interface {
	GetProviders() ([]ports.ProviderInfo, error)
}

// OperationsService builds the operator's report. It implements ports.OperationsReporter.
type OperationsService struct {
	tasks     opsTaskSource
	providers opsProviderSource
	usage     ports.UsageQuerier
	brain     ports.BrainService
	now       func() time.Time
}

// NewOperationsService creates the reporter. usage and brain may be nil; their parts are then left out.
func NewOperationsService(tasks opsTaskSource, providers opsProviderSource, usage ports.UsageQuerier, brain ports.BrainService) *OperationsService {
	return &OperationsService{tasks: tasks, providers: providers, usage: usage, brain: brain, now: time.Now}
}

// GetOperations builds the report. A part that cannot be read makes its service not ready and says why; it
// does not fail the report, because "the store is down" is the answer an operator needs.
func (s *OperationsService) GetOperations(ctx context.Context, projectPath string) (domain.Operations, error) {
	now := s.now()
	out := domain.Operations{
		GeneratedAt: now,
		Backlog:     map[string]int{},
		Errors:      domain.ErrorSummary{Recent: []domain.RecentFailure{}},
		Routing:     domain.RoutingSummary{Unavailable: []string{}},
		Cost:        domain.CostSummary{WindowHours: domain.CostWindowHours},
	}
	out.Services = append(out.Services, s.readStore(&out), s.readProviders(&out))
	if s.usage != nil {
		out.Services = append(out.Services, s.readCost(ctx, now, &out))
	}
	if s.brain != nil && projectPath != "" {
		out.Services = append(out.Services, s.readIngestion(ctx, projectPath, &out))
	}
	out.Ready = true
	for _, svc := range out.Services {
		out.Ready = out.Ready && svc.Ready
	}
	return out, nil
}

// readStore fills the backlog and the failures from the task store.
func (s *OperationsService) readStore(out *domain.Operations) domain.ServiceReadiness {
	tasks, err := s.tasks.GetAllTasks()
	if err != nil {
		return domain.ServiceReadiness{Name: "store", Detail: RedactSecrets(err.Error())}
	}
	var failed []domain.Task
	for _, t := range tasks {
		out.Backlog[string(t.Status)]++
		if t.Status == domain.StatusFailed {
			failed = append(failed, t)
		}
	}
	out.Errors.Failed = len(failed)
	sort.Slice(failed, func(i, j int) bool { return failed[i].UpdatedAt.After(failed[j].UpdatedAt) })
	for i, t := range failed {
		if i == domain.RecentFailureLimit {
			break
		}
		out.Errors.Recent = append(out.Errors.Recent, domain.RecentFailure{TaskID: t.ID, ProjectPath: t.ProjectPath, At: t.UpdatedAt, Reason: failureReason(t.Logs)})
	}
	return domain.ServiceReadiness{Name: "store", Ready: true}
}

// failureReason is the last non-empty log line, with secrets removed and the length capped.
func failureReason(logs string) string {
	lines := strings.Split(strings.TrimSpace(logs), "\n")
	reason := RedactSecrets(strings.TrimSpace(lines[len(lines)-1]))
	if len(reason) > maxReasonLen {
		reason = reason[:maxReasonLen]
	}
	return reason
}

// readProviders fills the routing summary. The service is ready when at least one provider can take work.
func (s *OperationsService) readProviders(out *domain.Operations) domain.ServiceReadiness {
	list, err := s.providers.GetProviders()
	if err != nil {
		return domain.ServiceReadiness{Name: "providers", Detail: RedactSecrets(err.Error())}
	}
	out.Routing.Providers = len(list)
	for _, p := range list {
		switch {
		case p.RateLimited:
			out.Routing.RateLimited++
			out.Routing.Unavailable = append(out.Routing.Unavailable, p.Name)
		case !p.Active:
			out.Routing.Unavailable = append(out.Routing.Unavailable, p.Name)
		default:
			out.Routing.Active++
		}
	}
	if out.Routing.Active == 0 {
		return domain.ServiceReadiness{Name: "providers", Detail: "no provider can take work"}
	}
	return domain.ServiceReadiness{Name: "providers", Ready: true}
}

// readCost adds up the usage ledger of the cost window.
func (s *OperationsService) readCost(ctx context.Context, now time.Time, out *domain.Operations) domain.ServiceReadiness {
	sums, err := s.usage.GetUsage(ctx, now.Add(-domain.CostWindowHours*time.Hour))
	if err != nil {
		return domain.ServiceReadiness{Name: "ledger", Detail: RedactSecrets(err.Error())}
	}
	total := domain.UsageTotals(sums)
	out.Cost.Calls, out.Cost.InputTokens, out.Cost.OutputTokens, out.Cost.CostUSD = total.Calls, total.InputTokens, total.OutputTokens, total.CostUSD
	return domain.ServiceReadiness{Name: "ledger", Ready: true}
}

// readIngestion reads the brain's state for one project.
func (s *OperationsService) readIngestion(ctx context.Context, projectPath string, out *domain.Operations) domain.ServiceReadiness {
	st, err := s.brain.GetStatus(ctx, projectPath)
	if err != nil {
		return domain.ServiceReadiness{Name: "brain", Detail: RedactSecrets(err.Error())}
	}
	out.Ingestion = &st
	return domain.ServiceReadiness{Name: "brain", Ready: true}
}
