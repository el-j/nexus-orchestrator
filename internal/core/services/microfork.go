package services

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"strings"
)

// microForkDecision is a deterministic, zero-LLM routing decision made in microseconds
// after a verification or tool failure.
type microForkDecision int

const (
	// forkRetry lets the current coding workhorse (e.g. Sonnet) fix a first-time failure.
	forkRetry microForkDecision = iota
	// forkEscalateAdvisor invokes the frontier advisor (e.g. Opus) when the same error repeats twice.
	forkEscalateAdvisor
	// forkStop halts an unrecoverable loop when the exact same error repeats after advisor intervention.
	forkStop
)

var (
	reLineCol    = regexp.MustCompile(`:\d+(?::\d+)?`)
	reHexAddr    = regexp.MustCompile(`0x[0-9a-fA-F]+`)
	reWhitespace = regexp.MustCompile(`\s+`)
)

// normalizeErrorSignature collapses volatile line numbers, hex addresses, ANSI codes,
// and whitespace into a stable fingerprint for stuck-loop detection.
func normalizeErrorSignature(raw string) string {
	clean := stripTerminalEscapes(raw)
	lines := strings.Split(clean, "\n")
	var kept []string
	for _, l := range lines {
		l = strings.TrimSpace(l)
		if l == "" {
			continue
		}
		kept = append(kept, l)
		if len(kept) >= 4 {
			break
		}
	}
	joined := strings.ToLower(strings.Join(kept, " | "))
	joined = reLineCol.ReplaceAllString(joined, ":N")
	joined = reHexAddr.ReplaceAllString(joined, "0xHEX")
	joined = reWhitespace.ReplaceAllString(joined, " ")
	sum := sha256.Sum256([]byte(joined))
	return hex.EncodeToString(sum[:8])
}

// errorTracker tracks normalized failure fingerprints across agent turns to decide
// deterministically between retrying on the workhorse, escalating to the advisor, or stopping.
type errorTracker struct {
	counts map[string]int
}

// Record logs one verification failure and returns the deterministic micro-fork decision:
// 1st occurrence -> forkRetry, 2nd identical error -> forkEscalateAdvisor, 3rd+ -> forkStop.
func (t *errorTracker) Record(rawErr string) microForkDecision {
	if t.counts == nil {
		t.counts = make(map[string]int)
	}
	sig := normalizeErrorSignature(rawErr)
	t.counts[sig]++
	switch t.counts[sig] {
	case 1:
		return forkRetry
	case 2:
		return forkEscalateAdvisor
	default:
		return forkStop
	}
}
