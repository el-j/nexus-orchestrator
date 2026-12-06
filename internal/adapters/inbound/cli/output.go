package cli

import (
	"encoding/json"

	"github.com/spf13/cobra"
)

// printJSON writes v to the command's output as indented JSON, the format every CLI command that
// prints a record or a list uses.
func printJSON(cmd *cobra.Command, v any) error {
	enc := json.NewEncoder(cmd.OutOrStdout())
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}
