package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"gitlab.com/ariel-frischer/arc-agent/pkg/arcagent"
)

func TestValidateCommandAcceptsValidFileAndDirectory(t *testing.T) {
	tests := map[string]struct {
		path string
		want string
	}{
		"valid file": {
			path: filepath.Join("..", "..", "pkg", "arcagent", "testdata", "valid", "bitly", arcagent.RequirementsFilename),
			want: "valid",
		},
		"valid directory": {
			path: filepath.Join("..", "..", "pkg", "arcagent", "testdata", "valid", "bitly"),
			want: "valid",
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			output, err := executeValidateForTest(tt.path)
			if err != nil {
				t.Fatalf("validating: %v", err)
			}
			if !strings.Contains(output, tt.want) {
				t.Fatalf("output %q missing %q", output, tt.want)
			}
		})
	}
}

func TestValidateCommandRejectsInvalidFileAndDirectory(t *testing.T) {
	tests := map[string]struct {
		path string
		want string
	}{
		"invalid file": {
			path: filepath.Join("..", "..", "pkg", "arcagent", "testdata", "invalid", "missing-required-field", arcagent.RequirementsFilename),
			want: "problem is required",
		},
		"invalid directory": {
			path: filepath.Join("..", "..", "pkg", "arcagent", "testdata", "invalid", "missing-expected-file"),
			want: arcagent.EntitiesFilename,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			output, err := executeValidateForTest(tt.path)
			if err == nil {
				t.Fatalf("expected validation error")
			}
			if !strings.Contains(output, tt.want) {
				t.Fatalf("output %q missing %q", output, tt.want)
			}
		})
	}
}

func TestValidateCommandRejectsNonexistentPath(t *testing.T) {
	output, err := executeValidateForTest(filepath.Join(t.TempDir(), "missing"))
	if err == nil {
		t.Fatalf("expected missing path error")
	}
	if !strings.Contains(output, "does not exist") {
		t.Fatalf("output %q missing not found detail", output)
	}
}

func TestValidateCommandRequiresOnePath(t *testing.T) {
	if err := validateCmd.Args(&cobra.Command{}, nil); err == nil {
		t.Fatalf("expected arg validation error")
	}
}

func executeValidateForTest(path string) (string, error) {
	var output bytes.Buffer
	cmd := &cobra.Command{}
	cmd.SetOut(&output)
	cmd.SetErr(&output)
	err := runValidate(cmd, []string{path})
	return output.String(), err
}
