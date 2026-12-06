package cli

import (
	"encoding/json"
	"fmt"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"

	"github.com/spf13/cobra"
)

// newCapabilitiesCmd returns the `nexus capabilities` command: what the daemon is, which contract version
// it speaks, how to authenticate and what it can and cannot do. It exits non-zero when this CLI's contract
// version cannot use the daemon, so a script can gate on it.
func newCapabilitiesCmd(orch ports.Orchestrator) *cobra.Command {
	var asJSON bool
	var client string
	cmd := &cobra.Command{
		Use:   "capabilities",
		Short: "Show the daemon's version, API version, auth mode and supported capabilities",
		RunE: func(cmd *cobra.Command, _ []string) error {
			rep, ok := orch.(ports.CapabilityReporter)
			if !ok {
				return fmt.Errorf("capabilities: the daemon cannot report its capabilities")
			}
			got, err := rep.GetCapabilities(cmd.Context(), client)
			if err != nil {
				return fmt.Errorf("capabilities: %w", err)
			}
			out := cmd.OutOrStdout()
			if asJSON {
				data, _ := json.MarshalIndent(got, "", "  ") // plain structs always encode
				fmt.Fprintln(out, string(data))
			} else {
				printCapabilities(cmd, got)
			}
			if got.Compatibility != nil && !got.Compatibility.Compatible {
				return fmt.Errorf("capabilities: incompatible client: %s", got.Compatibility.Reason)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "print the report as JSON")
	cmd.Flags().StringVar(&client, "client-contract", domain.APIVersion, "contract version to check against the daemon; empty skips the check")
	return cmd
}

// printCapabilities writes the report as text.
func printCapabilities(cmd *cobra.Command, c domain.Capabilities) {
	out := cmd.OutOrStdout()
	fmt.Fprintf(out, "%s %s (commit %s, built %s)\n", c.Service, c.Build.Version, c.Build.Commit, c.Build.BuildDate)
	fmt.Fprintf(out, "API version: %s\n", c.APIVersion)
	fmt.Fprintf(out, "Authentication: %s (modes: %v)\n", c.Auth.Active, c.Auth.Modes)
	if v := c.Compatibility; v != nil {
		if v.Compatible {
			fmt.Fprintf(out, "Client contract %s: compatible\n", v.ClientContract)
		} else {
			fmt.Fprintf(out, "Client contract %s: INCOMPATIBLE: %s\n", v.ClientContract, v.Reason)
		}
	}
	fmt.Fprintln(out, "Capabilities:")
	for _, cap := range c.Capabilities {
		mark := "yes"
		if !cap.Supported {
			mark = "no "
		}
		fmt.Fprintf(out, "  %s  %-20s %s\n", mark, cap.Name, cap.Detail)
	}
}
