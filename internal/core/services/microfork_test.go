package services

import "testing"

func TestNormalizeErrorSignatureAndTracker(t *testing.T) {
	sig1 := normalizeErrorSignature("\x1b[31mfoo.go:12:4: undefined: Bar\x1b[0m\n\nptr=0xdeadbeef\nextra1\nextra2\nextra3\nextra4")
	sig2 := normalizeErrorSignature("foo.go:99:1: undefined: Bar\nptr=0xcafebabe\nextra1\nextra2\nextra3")
	if sig1 != sig2 {
		t.Fatalf("expected identical normalized signatures, got %s vs %s", sig1, sig2)
	}

	var tr errorTracker
	if got := tr.Record("foo.go:12: undefined: Bar"); got != forkRetry {
		t.Fatalf("1st error: want forkRetry, got %v", got)
	}
	if got := tr.Record("foo.go:45: undefined: Bar"); got != forkEscalateAdvisor {
		t.Fatalf("2nd identical error: want forkEscalateAdvisor, got %v", got)
	}
	if got := tr.Record("foo.go:78: undefined: Bar"); got != forkStop {
		t.Fatalf("3rd identical error: want forkStop, got %v", got)
	}
	// A distinct error starts fresh at forkRetry.
	if got := tr.Record("bar.go:1: syntax error"); got != forkRetry {
		t.Fatalf("distinct error: want forkRetry, got %v", got)
	}
}
