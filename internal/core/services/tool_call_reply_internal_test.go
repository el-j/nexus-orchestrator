package services

import (
	"errors"
	"testing"
)

// A model that answers only with tool-call markup produced no text: the daemon offers no tools, so
// nothing will ever run that call. Completing the task with that markup as "the code" hides the failure.
func TestNonEmptyRejectsAReplyThatIsOnlyToolCallMarkup(t *testing.T) {
	onlyMarkup := []string{
		"<tool_call>\n{\"name\":\"write_file\",\"arguments\":{\"path\":\"a.go\"}}\n</tool_call>",
		"  <tool_call>{\"name\":\"x\"}</tool_call>\n<tool_call>{\"name\":\"y\"}</tool_call>  ",
		"<function_calls><invoke name=\"x\"><parameter name=\"p\">1</parameter></invoke></function_calls>",
		"<|tool_call|>{\"name\":\"x\"}<|/tool_call|>",
		"[TOOL_CALLS][{\"name\":\"x\",\"arguments\":{}}]",
	}
	for _, reply := range onlyMarkup {
		if _, err := nonEmpty(reply, nil); !errors.Is(err, errToolCallOnly) {
			t.Errorf("%q: err = %v, want errToolCallOnly", reply, err)
		}
	}
}

func TestNonEmptyKeepsRealAnswersEvenWhenTheyMentionToolCalls(t *testing.T) {
	for _, reply := range []string{
		"package main\n\nfunc main() {}\n",
		"Here is the fix.\n<tool_call>{\"name\":\"x\"}</tool_call>\nDone.",
		"The `<tool_call>` tag is not used here.",
	} {
		got, err := nonEmpty(reply, nil)
		if err != nil || got != reply {
			t.Errorf("%q: got %q, %v, want the reply back", reply, got, err)
		}
	}
}
