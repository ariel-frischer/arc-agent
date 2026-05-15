package main

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"gitlab.com/ariel-frischer/arc-agent/internal/config"
	"gitlab.com/ariel-frischer/arc-agent/pkg/arcagent"
)

var renderOptions = struct {
	format              string
	json                bool
	excalidrawTheme     string
	excalidrawCanvasURL string
}{}

var renderCmd = &cobra.Command{
	Use:   "render <workspace>",
	Short: "Render validated design outputs",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		format, _ := cmd.Flags().GetString("format")
		return runRender(cmd, args, format)
	},
}

func init() {
	renderCmd.Flags().StringVar(&renderOptions.format, "format", "", "output format: markdown, mermaid, svg, png, excalidraw, all, or comma list")
	renderCmd.Flags().BoolVar(&renderOptions.json, "json", false, "print machine-readable render outcome")
	renderCmd.Flags().StringVar(&renderOptions.excalidrawTheme, "excalidraw-theme", "", "theme for excalidraw output: light or dark")
	renderCmd.Flags().StringVar(&renderOptions.excalidrawCanvasURL, "excalidraw-canvas-url", "", "Excalidraw canvas server URL for excalidraw-png/excalidraw-svg")
}

func runRender(cmd *cobra.Command, args []string, format string) error {
	workspace := args[0]
	jsonOutput, _ := cmd.Flags().GetBool("json")
	themeOverride, _ := cmd.Flags().GetString("excalidraw-theme")
	canvasURL, _ := cmd.Flags().GetString("excalidraw-canvas-url")
	formats, effectiveFormat, excalidrawTheme, err := selectedRenderOptions(format, themeOverride)
	if err != nil {
		if jsonOutput {
			silenceCobraErrorOutput(cmd)
			if writeErr := writeRenderJSON(cmd, renderJSONOutcome{
				Workspace: workspace,
				Format:    strings.TrimSpace(format),
				Error:     err.Error(),
			}); writeErr != nil {
				return writeErr
			}
		} else {
			_, _ = fmt.Fprintln(cmd.ErrOrStderr(), err)
		}
		return err
	}
	rendered, err := renderWorkspace(workspace, formats, excalidrawTheme, canvasURL)
	if err != nil {
		if jsonOutput {
			silenceCobraErrorOutput(cmd)
			if writeErr := writeRenderJSON(cmd, renderJSONOutcome{
				Workspace: workspace,
				Format:    effectiveFormat,
				Rendered:  rendered,
				Error:     err.Error(),
			}); writeErr != nil {
				return writeErr
			}
			return err
		}
		_, _ = fmt.Fprintln(cmd.ErrOrStderr(), err)
		return err
	}
	if jsonOutput {
		return writeRenderJSON(cmd, renderJSONOutcome{
			Workspace: workspace,
			Format:    effectiveFormat,
			Rendered:  rendered,
		})
	}
	_, err = fmt.Fprintf(cmd.OutOrStdout(), "rendered %s: %s\n", effectiveFormat, workspace)
	return err
}

func selectedRenderOptions(format string, themeOverride string) ([]string, string, string, error) {
	format = strings.TrimSpace(format)
	themeOverride = strings.TrimSpace(themeOverride)
	if themeOverride != "" && !isExcalidrawTheme(themeOverride) {
		return nil, "", "", fmt.Errorf("excalidraw theme must be light or dark")
	}
	cfg, err := config.Load(selectedConfigPath())
	if err != nil {
		return nil, "", "", err
	}
	excalidrawTheme := themeOverride
	if excalidrawTheme == "" {
		excalidrawTheme = strings.TrimSpace(cfg.ExcalidrawTheme)
	}
	if excalidrawTheme != "" && !isExcalidrawTheme(excalidrawTheme) {
		return nil, "", "", fmt.Errorf("excalidraw theme must be light or dark")
	}
	if format != "" {
		formats, err := expandRenderFormats(format)
		return formats, format, excalidrawTheme, err
	}

	if len(cfg.RenderFormats) > 0 {
		joined := strings.Join(cfg.RenderFormats, ",")
		formats, err := expandRenderFormats(joined)
		return formats, strings.Join(formats, ","), excalidrawTheme, err
	}
	formats, err := expandRenderFormats("all")
	return formats, "all", excalidrawTheme, err
}

func expandRenderFormats(format string) ([]string, error) {
	var formats []string
	seen := map[string]bool{}
	for _, part := range strings.Split(format, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if part == "all" {
			for _, expanded := range []string{"markdown", "mermaid"} {
				if !seen[expanded] {
					formats = append(formats, expanded)
					seen[expanded] = true
				}
			}
			continue
		}
		if !isRenderFormat(part) {
			return nil, fmt.Errorf("format must be markdown, mermaid, svg, png, excalidraw, excalidraw-svg, excalidraw-png, all, or a comma list")
		}
		if !seen[part] {
			formats = append(formats, part)
			seen[part] = true
		}
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("format must be markdown, mermaid, svg, png, excalidraw, excalidraw-svg, excalidraw-png, all, or a comma list")
	}
	return formats, nil
}

func isRenderFormat(format string) bool {
	switch format {
	case "markdown", "mermaid", "svg", "png", "excalidraw", "excalidraw-svg", "excalidraw-png":
		return true
	default:
		return false
	}
}

func isExcalidrawTheme(theme string) bool {
	switch strings.ToLower(theme) {
	case "light", "dark":
		return true
	default:
		return false
	}
}

func renderWorkspace(workspace string, formats []string, excalidrawTheme string, excalidrawCanvasURL string) ([]string, error) {
	var rendered []string
	for _, format := range formats {
		filename, err := renderWorkspaceFormat(workspace, format, excalidrawTheme, excalidrawCanvasURL)
		if err != nil {
			return rendered, err
		}
		rendered = append(rendered, filename)
	}
	return rendered, nil
}

func renderWorkspaceFormat(workspace string, format string, excalidrawTheme string, excalidrawCanvasURL string) (string, error) {
	switch format {
	case "markdown":
		return arcagent.MarkdownFilename, arcagent.RenderMarkdown(workspace)
	case "mermaid":
		return arcagent.MermaidFilename, arcagent.RenderMermaid(workspace)
	case "svg":
		return arcagent.SVGFilename, arcagent.RenderSVG(workspace)
	case "png":
		return arcagent.PNGFilename, arcagent.RenderPNG(workspace)
	case "excalidraw":
		return arcagent.ExcalidrawFilename, arcagent.RenderExcalidrawWithOptions(workspace, arcagent.ExcalidrawRenderOptions{Theme: excalidrawTheme})
	case "excalidraw-svg":
		return arcagent.ExcalidrawSVGFilename, arcagent.RenderExcalidrawSVG(workspace, arcagent.ExcalidrawImageRenderOptions{CanvasURL: excalidrawCanvasURL})
	case "excalidraw-png":
		return arcagent.ExcalidrawPNGFilename, arcagent.RenderExcalidrawPNG(workspace, arcagent.ExcalidrawImageRenderOptions{CanvasURL: excalidrawCanvasURL})
	default:
		return "", fmt.Errorf("format must be markdown, mermaid, svg, png, excalidraw, excalidraw-svg, excalidraw-png, all, or a comma list")
	}
}

type renderJSONOutcome struct {
	Workspace string   `json:"workspace"`
	Format    string   `json:"format"`
	Rendered  []string `json:"rendered"`
	Error     string   `json:"error,omitempty"`
}

func writeRenderJSON(cmd *cobra.Command, outcome renderJSONOutcome) error {
	encoder := json.NewEncoder(cmd.OutOrStdout())
	encoder.SetIndent("", "  ")
	return encoder.Encode(outcome)
}
