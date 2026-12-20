package cli

import (
	"fmt"
	"strings"
	"time"

	"nexus-orchestrator/internal/core/ports"

	"github.com/spf13/cobra"
)

// newMissionsCmd returns `nexus missions`: the tasks being worked on right now with their live progress.
func newMissionsCmd(orch ports.Orchestrator) *cobra.Command {
	return &cobra.Command{
		Use:   "missions",
		Short: "Show the tasks being worked on now: provider, turn, latest step and verification",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			missions, err := orch.Missions(cmd.Context())
			if err != nil {
				return fmt.Errorf("missions: %w", err)
			}
			out := cmd.OutOrStdout()
			if len(missions) == 0 {
				fmt.Fprintln(out, "Nothing is being worked on.")
				return nil
			}
			for _, m := range missions {
				fmt.Fprintf(out, "%s  %s  %s\n", m.TaskID, time.Since(m.StartedAt).Round(time.Second), m.Title)
				fmt.Fprintf(out, "  %s  turn %d/%d  verify: %s\n", preferenceLabel(m.Provider, m.Model), m.Turn, m.MaxTurns, m.Verify)
				if m.Step != "" {
					fmt.Fprintf(out, "  step: %s\n", m.Step)
				}
				if len(m.Tail) > 0 {
					fmt.Fprintf(out, "  | %s\n", strings.Join(m.Tail[max(0, len(m.Tail)-3):], "\n  | "))
				}
			}
			return nil
		},
	}
}
