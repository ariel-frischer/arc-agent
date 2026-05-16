package main

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/ariel-frischer/arc-agent/internal/config"
	"github.com/ariel-frischer/arc-agent/pkg/arcagent"
	"github.com/spf13/cobra"
)

var renderOptions = struct {
	format                  string
	json                    bool
	excalidrawTheme         string
	excalidrawExporter      string
	excalidrawExportCommand string
	excalidrawExportScale   int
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
	renderCmd.Flags().StringVar(&renderOptions.excalidrawExporter, "excalidraw-exporter", "", "excalidraw image exporter: excalirender or none")
	renderCmd.Flags().StringVar(&renderOptions.excalidrawExportCommand, "excalidraw-export-command", "", "command path for excalirender")
	renderCmd.Flags().IntVar(&renderOptions.excalidrawExportScale, "excalidraw-export-scale", 0, "scale for excalirender PNG/SVG export")
}

func runRender(cmd *cobra.Command, args []string, format string) error {
	workspace := args[0]
	jsonOutput, _ := cmd.Flags().GetBool("json")
	themeOverride, _ := cmd.Flags().GetString("excalidraw-theme")
	exporterOverride, _ := cmd.Flags().GetString("excalidraw-exporter")
	exportCommandOverride, _ := cmd.Flags().GetString("excalidraw-export-command")
	exportScaleOverride, _ := cmd.Flags().GetInt("excalidraw-export-scale")
	selection, err := selectedRenderOptions(format, themeOverride, exporterOverride, exportCommandOverride, exportScaleOverride)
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
	rendered, err := renderWorkspace(workspace, selection)
	if err != nil {
		if jsonOutput {
			silenceCobraErrorOutput(cmd)
			if writeErr := writeRenderJSON(cmd, renderJSONOutcome{
				Workspace: workspace,
				Format:    selection.effectiveFormat,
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
			Format:    selection.effectiveFormat,
			Rendered:  rendered,
		})
	}
	_, err = fmt.Fprintf(cmd.OutOrStdout(), "rendered %s: %s\n", selection.effectiveFormat, workspace)
	return err
}

type renderSelection struct {
	formats                 []string
	effectiveFormat         string
	excalidrawTheme         string
	excalidrawExporter      string
	excalidrawExportCommand string
	excalidrawExportScale   int
}

func selectedRenderOptions(format string, themeOverride string, exporterOverride string, exportCommandOverride string, exportScaleOverride int) (renderSelection, error) {
	format = strings.TrimSpace(format)
	themeOverride = strings.TrimSpace(themeOverride)
	if themeOverride != "" && !isExcalidrawTheme(themeOverride) {
		return renderSelection{}, fmt.Errorf("excalidraw theme must be light or dark")
	}
	cfg, err := config.Load(selectedConfigPath())
	if err != nil {
		return renderSelection{}, err
	}
	excalidrawTheme := themeOverride
	if excalidrawTheme == "" {
		excalidrawTheme = strings.TrimSpace(cfg.ExcalidrawTheme)
	}
	if excalidrawTheme != "" && !isExcalidrawTheme(excalidrawTheme) {
		return renderSelection{}, fmt.Errorf("excalidraw theme must be light or dark")
	}
	excalidrawExporter := strings.TrimSpace(exporterOverride)
	if excalidrawExporter == "" {
		excalidrawExporter = strings.TrimSpace(cfg.ExcalidrawExporter)
	}
	if excalidrawExporter != "" && !isExcalidrawExporter(excalidrawExporter) {
		return renderSelection{}, fmt.Errorf("excalidraw exporter must be excalirender or none")
	}
	exportCommand := strings.TrimSpace(exportCommandOverride)
	if exportCommand == "" {
		exportCommand = strings.TrimSpace(cfg.ExcalidrawExportCommand)
	}
	exportScale := exportScaleOverride
	if exportScale == 0 {
		exportScale = cfg.ExcalidrawExportScale
	}
	if exportScale < 0 {
		return renderSelection{}, fmt.Errorf("excalidraw export scale must be greater than zero")
	}
	selection := renderSelection{
		excalidrawTheme:         excalidrawTheme,
		excalidrawExporter:      excalidrawExporter,
		excalidrawExportCommand: exportCommand,
		excalidrawExportScale:   exportScale,
	}
	if format != "" {
		formats, err := expandRenderFormats(format)
		selection.formats = formats
		selection.effectiveFormat = format
		return selection, err
	}

	if len(cfg.RenderFormats) > 0 {
		joined := strings.Join(cfg.RenderFormats, ",")
		formats, err := expandRenderFormats(joined)
		selection.formats = formats
		selection.effectiveFormat = strings.Join(formats, ",")
		return selection, err
	}
	formats, err := expandRenderFormats("all")
	selection.formats = formats
	selection.effectiveFormat = "all"
	return selection, err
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

func isExcalidrawExporter(exporter string) bool {
	switch strings.ToLower(exporter) {
	case "excalirender", "none":
		return true
	default:
		return false
	}
}

func renderWorkspace(workspace string, selection renderSelection) ([]string, error) {
	var rendered []string
	for _, format := range selection.formats {
		filename, err := renderWorkspaceFormat(workspace, format, selection)
		if err != nil {
			return rendered, err
		}
		rendered = append(rendered, filename)
	}
	return rendered, nil
}

func renderWorkspaceFormat(workspace string, format string, selection renderSelection) (string, error) {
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
		return arcagent.ExcalidrawFilename, arcagent.RenderExcalidrawWithOptions(workspace, arcagent.ExcalidrawRenderOptions{Theme: selection.excalidrawTheme})
	case "excalidraw-svg":
		return arcagent.ExcalidrawSVGFilename, arcagent.RenderExcalidrawSVG(workspace, excalidrawImageOptions(selection))
	case "excalidraw-png":
		return arcagent.ExcalidrawPNGFilename, arcagent.RenderExcalidrawPNG(workspace, excalidrawImageOptions(selection))
	default:
		return "", fmt.Errorf("format must be markdown, mermaid, svg, png, excalidraw, excalidraw-svg, excalidraw-png, all, or a comma list")
	}
}

func excalidrawImageOptions(selection renderSelection) arcagent.ExcalidrawImageRenderOptions {
	return arcagent.ExcalidrawImageRenderOptions{
		Exporter: selection.excalidrawExporter,
		Command:  selection.excalidrawExportCommand,
		Scale:    selection.excalidrawExportScale,
		Theme:    selection.excalidrawTheme,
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
