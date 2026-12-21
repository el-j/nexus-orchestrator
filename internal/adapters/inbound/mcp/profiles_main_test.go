package mcp

import (
	"os"
	"testing"
)

// TestMain lists every tool for the tests of this package: most of them walk the whole catalogue. The
// profile tests set NEXUS_MCP_TOOLS themselves.
func TestMain(m *testing.M) {
	_ = os.Setenv("NEXUS_MCP_TOOLS", ProfileAll)
	os.Exit(m.Run())
}
