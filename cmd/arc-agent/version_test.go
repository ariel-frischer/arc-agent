package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestPrettyVersionPrintsLogo(t *testing.T) {
	var output bytes.Buffer

	if err := printPrettyVersion(&output); err != nil {
		t.Fatalf("print pretty version: %v", err)
	}

	rendered := output.String()
	for _, line := range logoLines {
		if !strings.Contains(rendered, line) {
			t.Fatalf("pretty version output missing logo line %q:\n%s", line, rendered)
		}
	}
	if !strings.Contains(rendered, "arc-agent") {
		t.Fatalf("pretty version output missing command name:\n%s", rendered)
	}
}

func TestPlainVersionOmitsLogo(t *testing.T) {
	var output bytes.Buffer

	if err := printPlainVersion(&output); err != nil {
		t.Fatalf("print plain version: %v", err)
	}

	rendered := output.String()
	for _, line := range logoLines {
		if strings.Contains(rendered, line) {
			t.Fatalf("plain version output should not include logo line %q:\n%s", line, rendered)
		}
	}
}
