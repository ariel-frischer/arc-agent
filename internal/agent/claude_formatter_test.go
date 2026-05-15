package agent

import (
	"bytes"
	"strings"
	"testing"

	"github.com/fatih/color"
)

func TestClaudeFormatterFormatsStreamJSON(t *testing.T) {
	color.NoColor = true
	t.Cleanup(func() { color.NoColor = false })

	var out bytes.Buffer
	formatter := NewClaudeFormatterWriter(CleanOutputOptions{
		Style:       CleanStyleCompact,
		LineNumbers: true,
	}, &out)

	_, err := formatter.Write([]byte(`{"type":"assistant","message":{"content":[{"type":"text","text":"Wrote the artifact.\n<system-reminder>ignore me</system-reminder>"}]}}` + "\n"))
	if err != nil {
		t.Fatalf("Write() error = %v", err)
	}
	_, err = formatter.Write([]byte(`{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Bash","input":{"command":"arc-agent validate designs/chat"}}]}}` + "\n"))
	if err != nil {
		t.Fatalf("Write() error = %v", err)
	}
	formatter.Flush()

	got := stripANSI(out.String())
	for _, want := range []string{
		"ASSISTANT (line 1) Wrote the artifact.",
		"TOOL: Bash (line 2)",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("output missing %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "system-reminder") || strings.Contains(got, "ignore me") {
		t.Fatalf("output should strip system reminders:\n%s", got)
	}
}

func TestClaudeFormatterRawPassesThrough(t *testing.T) {
	var out bytes.Buffer
	formatter := NewClaudeFormatterWriter(CleanOutputOptions{Style: CleanStyleRaw}, &out)

	_, err := formatter.Write([]byte("not json"))
	if err != nil {
		t.Fatalf("Write() error = %v", err)
	}
	formatter.Flush()

	if got := out.String(); got != "not json\n" {
		t.Fatalf("output = %q, want raw line", got)
	}
}
