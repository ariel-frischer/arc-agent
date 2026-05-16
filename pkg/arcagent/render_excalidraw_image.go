package arcagent

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	ExcalidrawExporterExcalirender = "excalirender"
	ExcalidrawExporterNone         = "none"
	DefaultExcalidrawExportScale   = 2
)

type ExcalidrawImageRenderOptions struct {
	Exporter string
	Command  string
	Scale    int
	Theme    string
}

// RenderExcalidrawPNG renders diagram.excalidraw.png from diagram.excalidraw via excalirender.
func RenderExcalidrawPNG(workspacePath string, options ExcalidrawImageRenderOptions) error {
	return renderExcalidrawImage(workspacePath, "png", ExcalidrawPNGFilename, options)
}

// RenderExcalidrawSVG renders diagram.excalidraw.svg from diagram.excalidraw via excalirender.
func RenderExcalidrawSVG(workspacePath string, options ExcalidrawImageRenderOptions) error {
	return renderExcalidrawImage(workspacePath, "svg", ExcalidrawSVGFilename, options)
}

func renderExcalidrawImage(workspacePath string, format string, filename string, options ExcalidrawImageRenderOptions) error {
	exporter := normalizeExcalidrawExporter(options.Exporter)
	if exporter == ExcalidrawExporterNone {
		return fmt.Errorf("excalidraw image export is disabled; set excalidraw_exporter: excalirender or pass --excalidraw-exporter excalirender")
	}
	if exporter != ExcalidrawExporterExcalirender {
		return fmt.Errorf("unsupported excalidraw exporter %q; supported values are excalirender and none", options.Exporter)
	}

	if err := RenderExcalidrawWithOptions(workspacePath, ExcalidrawRenderOptions{Theme: options.Theme}); err != nil {
		return err
	}
	input := filepath.Join(workspacePath, ExcalidrawFilename)
	output := filepath.Join(workspacePath, filename)
	return runExcalirender(input, output, options)
}

func runExcalirender(input string, output string, options ExcalidrawImageRenderOptions) error {
	command := strings.TrimSpace(options.Command)
	if command == "" {
		command = ExcalidrawExporterExcalirender
	}
	scale := options.Scale
	if scale <= 0 {
		scale = DefaultExcalidrawExportScale
	}
	theme := normalizeExcalidrawTheme(options.Theme)
	args := []string{"-o", output, "-s", strconv.Itoa(scale)}
	if theme.name == "dark" {
		args = append(args, "--background", theme.background)
	}
	args = append(args, input)
	cmd := exec.Command(command, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	cmd.Stdout = ioDiscard{}
	if err := cmd.Run(); err != nil {
		if strings.Contains(err.Error(), "executable file not found") {
			return fmt.Errorf("excalirender is not installed or not on PATH; install it from https://github.com/JonRC/excalirender")
		}
		detail := strings.TrimSpace(stderr.String())
		if detail != "" {
			return fmt.Errorf("running excalirender: %w: %s", err, detail)
		}
		return fmt.Errorf("running excalirender: %w", err)
	}
	if _, err := os.Stat(output); err != nil {
		return fmt.Errorf("checking excalirender output %s: %w", output, err)
	}
	return nil
}

func normalizeExcalidrawExporter(exporter string) string {
	exporter = strings.ToLower(strings.TrimSpace(exporter))
	if exporter == "" {
		return ExcalidrawExporterExcalirender
	}
	return exporter
}

type ioDiscard struct{}

func (ioDiscard) Write(p []byte) (int, error) {
	return len(p), nil
}
