package cli

import (
	"errors"
	"fmt"

	"nexus-orchestrator/internal/core/ports"

	"github.com/spf13/cobra"
)

// newSessionsCmd returns `nexus sessions`: list the agent sessions and choose which provider and model do
// the work of one.
func newSessionsCmd(orch ports.Orchestrator) *cobra.Command {
	sessions := &cobra.Command{Use: "sessions", Short: "List agent sessions and choose the provider that does their work"}

	list := &cobra.Command{
		Use:   "list",
		Short: "List the agent sessions with their preferred provider and model",
		RunE: func(cmd *cobra.Command, _ []string) error {
			all, err := orch.ListAISessions(cmd.Context())
			if err != nil {
				return fmt.Errorf("sessions: %w", err)
			}
			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "%-38s  %-18s  %-13s  %s\n", "ID", "Agent", "Status", "Preferred")
			for _, s := range all {
				fmt.Fprintf(out, "%-38s  %-18s  %-13s  %s\n", s.ID, s.AgentName, s.Status, preferenceLabel(s.PreferredProvider, s.PreferredModel))
			}
			return nil
		},
	}

	var provider, model string
	var clear bool
	set := &cobra.Command{
		Use:   "set <session-id>",
		Short: "Choose the provider (and model) whose tasks of this session run on; tasks that name a provider keep it",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if clear == (provider != "") {
				return errors.New("sessions: give --provider (with an optional --model) or --clear, not both and not neither")
			}
			s, err := orch.SetAISessionPreference(cmd.Context(), args[0], provider, model)
			if err != nil {
				return fmt.Errorf("sessions: %w", err)
			}
			if clear {
				fmt.Fprintf(cmd.OutOrStdout(), "Session %s: preference cleared\n", s.ID)
				return nil
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Session %s now prefers %s\n", s.ID, preferenceLabel(s.PreferredProvider, s.PreferredModel))
			return nil
		},
	}
	set.Flags().StringVar(&provider, "provider", "", "name of a registered provider")
	set.Flags().StringVar(&model, "model", "", "model of that provider (optional)")
	set.Flags().BoolVar(&clear, "clear", false, "remove the preference")

	sessions.AddCommand(list, set)
	return sessions
}

// preferenceLabel shows a session's preference as "provider / model", or a dash when it has none.
func preferenceLabel(provider, model string) string {
	switch {
	case provider == "":
		return "—"
	case model == "":
		return provider
	}
	return provider + " / " + model
}
