package cli

import (
	"context"
	"fmt"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"

	"github.com/spf13/cobra"
)

// lifecycleOf returns the brain's knowledge lifecycle operations, or an error when it has none.
func lifecycleOf(brain ports.BrainService) (ports.KnowledgeLifecycle, error) {
	life, ok := brain.(ports.KnowledgeLifecycle)
	if !ok {
		return nil, fmt.Errorf("this brain service has no knowledge lifecycle")
	}
	return life, nil
}

// newBrainExportCmd builds "brain export": every entry of a project with its source and content hash.
func newBrainExportCmd(brain ports.BrainService) *cobra.Command {
	var project string
	cmd := &cobra.Command{
		Use:   "export",
		Short: "Export every knowledge entry of a project with its source and a content hash",
		RunE: func(cmd *cobra.Command, _ []string) error {
			life, err := lifecycleOf(brain)
			if err != nil {
				return fmt.Errorf("cli: brain export: %w", err)
			}
			out, err := life.ExportKnowledge(context.Background(), project)
			if err != nil {
				return fmt.Errorf("cli: brain export: %w", err)
			}
			return printJSON(cmd, out)
		},
	}
	cmd.Flags().StringVar(&project, "project", "", "Project path (required)")
	_ = cmd.MarkFlagRequired("project")
	return cmd
}

// newBrainPurgeCmd builds "brain purge": delete the entries a filter selects.
func newBrainPurgeCmd(brain ports.BrainService) *cobra.Command {
	var purge domain.KnowledgePurge
	var kind string
	cmd := &cobra.Command{
		Use:   "purge",
		Short: "Delete the knowledge entries a filter selects (--kind, --source, --older-than-days) or all of a project",
		RunE: func(cmd *cobra.Command, _ []string) error {
			life, err := lifecycleOf(brain)
			if err != nil {
				return fmt.Errorf("cli: brain purge: %w", err)
			}
			purge.Kind = domain.KnowledgeKind(kind)
			out, err := life.PurgeKnowledge(context.Background(), purge)
			if err != nil {
				return fmt.Errorf("cli: brain purge: %w", err)
			}
			return printJSON(cmd, out)
		},
	}
	cmd.Flags().StringVar(&purge.ProjectPath, "project", "", "Project path (required)")
	cmd.Flags().StringVar(&kind, "kind", "", "Only entries of this knowledge kind")
	cmd.Flags().StringVar(&purge.Source, "source", "", "Only entries from this source; a trailing * matches a prefix, for example file:*")
	cmd.Flags().IntVar(&purge.OlderThanDays, "older-than-days", 0, "Only entries not updated for this many days")
	cmd.Flags().BoolVar(&purge.All, "all", false, "Delete every entry of the project (cannot be combined with a filter)")
	_ = cmd.MarkFlagRequired("project")
	return cmd
}

// newBrainRefreshCmd builds "brain refresh": re-read the files the knowledge came from.
func newBrainRefreshCmd(brain ports.BrainService) *cobra.Command {
	var project string
	var dryRun bool
	cmd := &cobra.Command{
		Use:   "refresh",
		Short: "Re-read the files a project's knowledge came from and report unchanged, changed, missing or failed sources",
		RunE: func(cmd *cobra.Command, _ []string) error {
			life, err := lifecycleOf(brain)
			if err != nil {
				return fmt.Errorf("cli: brain refresh: %w", err)
			}
			out, err := life.RefreshKnowledge(context.Background(), project, dryRun)
			if err != nil {
				return fmt.Errorf("cli: brain refresh: %w", err)
			}
			return printJSON(cmd, out)
		},
	}
	cmd.Flags().StringVar(&project, "project", "", "Project path (required)")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "Only report; change nothing")
	_ = cmd.MarkFlagRequired("project")
	return cmd
}
