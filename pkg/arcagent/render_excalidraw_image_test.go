package arcagent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenderExcalidrawImageUsesExcalirender(t *testing.T) {
	dir := copyWorkspace(t, filepath.Join("testdata", "valid", "bitly"))
	command := fakeExcalirender(t)

	if err := RenderExcalidrawPNG(dir, ExcalidrawImageRenderOptions{Command: command, Theme: "dark"}); err != nil {
		t.Fatalf("rendering excalidraw png: %v", err)
	}

	output := readFile(t, filepath.Join(dir, ExcalidrawPNGFilename))
	if !strings.Contains(output, "format=png") {
		t.Fatalf("output = %q", output)
	}
	if strings.Contains(output, "dark=true") {
		t.Fatalf("did not expect excalirender dark mode flag in output: %q", output)
	}
	if !strings.Contains(output, "background=#18181b") {
		t.Fatalf("expected dark background in output: %q", output)
	}
}

func TestRenderExcalidrawImageLightThemeDoesNotForceDarkBackground(t *testing.T) {
	dir := copyWorkspace(t, filepath.Join("testdata", "valid", "bitly"))
	command := fakeExcalirender(t)

	if err := RenderExcalidrawPNG(dir, ExcalidrawImageRenderOptions{Command: command, Theme: "light"}); err != nil {
		t.Fatalf("rendering excalidraw png: %v", err)
	}

	output := readFile(t, filepath.Join(dir, ExcalidrawPNGFilename))
	if strings.Contains(output, "background=#18181b") {
		t.Fatalf("did not expect dark background in light output: %q", output)
	}
}

func TestRenderExcalidrawImageCanBeDisabled(t *testing.T) {
	dir := copyWorkspace(t, filepath.Join("testdata", "valid", "bitly"))

	err := RenderExcalidrawPNG(dir, ExcalidrawImageRenderOptions{Exporter: ExcalidrawExporterNone})
	if err == nil {
		t.Fatal("expected disabled exporter error")
	}
	if !strings.Contains(err.Error(), "excalidraw image export is disabled") {
		t.Fatalf("error = %q", err)
	}
}

func fakeExcalirender(t *testing.T) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "excalirender")
	script := `#!/bin/sh
out=""
dark="false"
background=""
while [ "$#" -gt 0 ]; do
  case "$1" in
    -o)
      shift
      out="$1"
      ;;
    -b|--background)
      shift
      background="$1"
      ;;
    --dark)
      dark="true"
      ;;
  esac
  shift
done
printf 'format=%s dark=%s background=%s args=%s\n' "${out##*.}" "$dark" "$background" "$*" > "$out"
`
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatalf("writing fake excalirender: %v", err)
	}
	return path
}
