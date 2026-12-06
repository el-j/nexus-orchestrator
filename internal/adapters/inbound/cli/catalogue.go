package cli

import (
	"sort"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// CommandInfo describes one command of one binary for the published contract.
type CommandInfo struct {
	// Binary is the executable the command belongs to.
	Binary string `json:"binary"`
	// Command is the full command path below the binary, empty for the binary itself.
	Command string `json:"command"`
	// Summary is the one-line description from the help text.
	Summary string `json:"summary"`
	// Flags lists the flag names of the command, without the dashes.
	Flags []string `json:"flags,omitempty"`
}

// Catalogue lists every command and flag of the nexus-cli, nexus-brain, nexus-router and nexus-runner
// binaries, built from the real command trees (with no daemon behind them). The published contract is
// generated from it.
func Catalogue() []CommandInfo {
	roots := map[string]*cobra.Command{
		"nexus-cli":    NewRootCmd(nil, nil),
		"nexus-brain":  NewBrainStandaloneCmd(nil),
		"nexus-router": NewRouterStandaloneCmd(nil, nil, nil),
		"nexus-runner": NewRunnerStandaloneCmd(nil, "."),
	}
	var out []CommandInfo
	for binary, root := range roots {
		walkCommands(binary, root, "", &out)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Binary != out[j].Binary {
			return out[i].Binary < out[j].Binary
		}
		return out[i].Command < out[j].Command
	})
	return out
}

// walkCommands appends cmd and everything below it. Cobra adds its own help and completion commands only
// when a command is executed, so they are not in the tree walked here.
func walkCommands(binary string, cmd *cobra.Command, path string, out *[]CommandInfo) {
	var flags []string
	cmd.LocalFlags().VisitAll(func(f *pflag.Flag) { flags = append(flags, f.Name) })
	sort.Strings(flags)
	*out = append(*out, CommandInfo{Binary: binary, Command: path, Summary: cmd.Short, Flags: flags})
	for _, sub := range cmd.Commands() {
		walkCommands(binary, sub, strings.TrimSpace(path+" "+sub.Name()), out)
	}
}
