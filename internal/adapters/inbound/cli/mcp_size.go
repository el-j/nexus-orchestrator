package cli

import (
	"encoding/json"
	"fmt"

	"nexus-orchestrator/internal/adapters/inbound/mcp"

	"github.com/spf13/cobra"
)

// newMCPSizeCmd returns `nexus mcp-size`: what the MCP tool definitions cost an agent on every request.
// It measures the server's own list offline, so it needs no running daemon.
func newMCPSizeCmd() *cobra.Command {
	var asJSON bool
	var top int
	var profile string
	cmd := &cobra.Command{
		Use:   "mcp-size",
		Short: "Show the size of the MCP tool definitions (characters and estimated tokens)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			r := mcp.MeasureProfile(profile)
			out := cmd.OutOrStdout()
			if asJSON {
				return json.NewEncoder(out).Encode(r)
			}
			rows := r.Tools
			if top > 0 && top < len(rows) {
				rows = rows[:top]
			}
			for _, t := range rows {
				fmt.Fprintf(out, "%6d  %5d  %s\n", t.Bytes, t.Tokens, t.Name)
			}
			fmt.Fprintf(out, "%6d  %5d  TOTAL (%s): %d tools, tokens (characters / 4)\n", r.TotalBytes, r.TotalTokens, profile, len(r.Tools))
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "print the report as JSON")
	cmd.Flags().StringVar(&profile, "profile", mcp.ProfileAll, "which tools/list to measure: core or all")
	cmd.Flags().IntVar(&top, "top", 0, "only the n largest tools (0 = all)")
	return cmd
}
