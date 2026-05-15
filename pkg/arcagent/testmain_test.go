package arcagent

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMain(m *testing.M) {
	if os.Getenv("ARC_AGENT_EXTERNAL_TESTS") == "1" {
		os.Exit(m.Run())
	}
	dir, err := os.MkdirTemp("", "arc-agent-test-bin-*")
	if err != nil {
		panic(err)
	}
	if err := writeFakeMMDC(filepath.Join(dir, "mmdc")); err != nil {
		panic(err)
	}
	previousPath := os.Getenv("PATH")
	if previousPath == "" {
		_ = os.Setenv("PATH", dir)
	} else {
		_ = os.Setenv("PATH", dir+string(os.PathListSeparator)+previousPath)
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

func writeFakeMMDC(path string) error {
	return os.WriteFile(path, []byte(`#!/bin/sh
out=""
while [ "$#" -gt 0 ]; do
  case "$1" in
    -o)
      out="$2"
      shift 2
      ;;
    *)
      shift
      ;;
  esac
done
if [ -n "$out" ]; then
  printf '<svg viewBox="0 0 800 600"></svg>\n' > "$out"
fi
`), 0o755)
}
