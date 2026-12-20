package mcp

import (
	"encoding/json"
	"sort"
)

// ToolSize is the size of one tool definition as tools/list sends it.
type ToolSize struct {
	// Name is the tool name.
	Name string `json:"name"`
	// Bytes is the length of the compact JSON of the definition.
	Bytes int `json:"bytes"`
	// Tokens is the estimated token count of Bytes.
	Tokens int `json:"tokens"`
}

// SizeReport is what a client pays, per request, for the tool definitions the server lists.
type SizeReport struct {
	// Tools lists every tool, the largest first.
	Tools []ToolSize `json:"tools"`
	// TotalBytes is the sum of the tool sizes.
	TotalBytes int `json:"totalBytes"`
	// TotalTokens is the estimated token count of TotalBytes.
	TotalTokens int `json:"totalTokens"`
}

// EstimateTokens estimates tokens from characters: four characters to a token, rounded up. It needs no
// tokenizer and no network; it is good enough to compare two lists, not to bill with.
func EstimateTokens(bytes int) int { return (bytes + 3) / 4 }

// MeasureTools measures the definitions that tools/list returns, so a growing list shows up in a test and
// in `nexus-cli mcp-size`.
func MeasureTools() SizeReport {
	list := toolList()
	r := SizeReport{Tools: make([]ToolSize, 0, len(list))}
	for _, t := range list {
		raw, _ := json.Marshal(t) // a toolDef is plain strings and maps: marshalling cannot fail
		r.Tools = append(r.Tools, ToolSize{Name: t.Name, Bytes: len(raw), Tokens: EstimateTokens(len(raw))})
		r.TotalBytes += len(raw)
	}
	r.TotalTokens = EstimateTokens(r.TotalBytes)
	sort.SliceStable(r.Tools, func(i, j int) bool { return r.Tools[i].Bytes > r.Tools[j].Bytes })
	return r
}
