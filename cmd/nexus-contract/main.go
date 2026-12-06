// Command nexus-contract regenerates the published service contract in docs/contract/ from the code.
// With -check it only reports which files are out of date and exits non-zero, which is what CI runs.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"nexus-orchestrator/internal/contract"
)

// main runs nexus-contract and exits with its status.
func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run does the work of main so a test can drive it; it returns the exit code.
func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("nexus-contract", flag.ContinueOnError)
	fs.SetOutput(stderr)
	root := fs.String("root", ".", "repository root")
	check := fs.Bool("check", false, "only report files that are out of date")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *check {
		stale, err := contract.Stale(*root)
		if err != nil {
			fmt.Fprintln(stderr, "nexus-contract:", err)
			return 1
		}
		if len(stale) > 0 {
			fmt.Fprintf(stderr, "out of date: %v; run `make contract`\n", stale)
			return 1
		}
		fmt.Fprintln(stdout, "contract is up to date")
		return 0
	}
	if err := contract.Write(*root); err != nil {
		fmt.Fprintln(stderr, "nexus-contract:", err)
		return 1
	}
	fmt.Fprintln(stdout, "wrote", contract.Dir)
	return 0
}
