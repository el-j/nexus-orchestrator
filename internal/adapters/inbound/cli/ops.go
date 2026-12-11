package cli

import (
	"encoding/json"
	"errors"
	"fmt"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"

	"github.com/spf13/cobra"
)

// newOpsCmd returns the `nexus ops` command: readiness, backlog, failures, routing and cost of the daemon.
// It exits non-zero when the daemon is not ready, so a script or a monitor can gate on it.
func newOpsCmd(orch ports.Orchestrator) *cobra.Command {
	var asJSON bool
	var project string
	cmd := &cobra.Command{
		Use:   "ops",
		Short: "Show readiness, backlog, failures, routing and cost of the daemon",
		RunE: func(cmd *cobra.Command, _ []string) error {
			rep, ok := orch.(ports.OperationsReporter)
			if !ok {
				return errors.New("ops: the daemon cannot report its operations")
			}
			got, err := rep.GetOperations(cmd.Context(), project)
			if err != nil {
				return fmt.Errorf("ops: %w", err)
			}
			if asJSON {
				data, _ := json.MarshalIndent(got, "", "  ") // plain structs always encode
				fmt.Fprintln(cmd.OutOrStdout(), string(data))
			} else {
				printOperations(cmd, got)
			}
			if !got.Ready {
				return errors.New("ops: the daemon is not ready")
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "print the report as JSON")
	cmd.Flags().StringVar(&project, "project", "", "also show the ingestion state of this project's brain")
	return cmd
}

// printOperations writes the report as text.
func printOperations(cmd *cobra.Command, o domain.Operations) {
	out := cmd.OutOrStdout()
	state := "READY"
	if !o.Ready {
		state = "NOT READY"
	}
	fmt.Fprintf(out, "%s\n", state)
	for _, s := range o.Services {
		mark := "ok"
		if !s.Ready {
			mark = "DOWN: " + s.Detail
		}
		fmt.Fprintf(out, "  %-10s %s\n", s.Name, mark)
	}
	fmt.Fprintf(out, "Backlog: %v\n", o.Backlog)
	fmt.Fprintf(out, "Failed tasks: %d\n", o.Errors.Failed)
	for _, f := range o.Errors.Recent {
		fmt.Fprintf(out, "  %s  %s\n", f.TaskID, f.Reason)
	}
	fmt.Fprintf(out, "Routing: %d providers, %d ready, %d rate limited, unavailable %v\n", o.Routing.Providers, o.Routing.Active, o.Routing.RateLimited, o.Routing.Unavailable)
	fmt.Fprintf(out, "Cost, last %dh: %d calls, %d in, %d out, $%.4f\n", o.Cost.WindowHours, o.Cost.Calls, o.Cost.InputTokens, o.Cost.OutputTokens, o.Cost.CostUSD)
	if i := o.Ingestion; i != nil {
		fmt.Fprintf(out, "Ingestion (%s): initialized %v, %d entries\n", i.ProjectPath, i.Initialized, i.EntryCount)
	}
}
