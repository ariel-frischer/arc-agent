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
	format string
	json   bool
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
}

func runRender(cmd *cobra.Command, args []string, format string) error {
	workspace := args[0]
	jsonOutput, _ := cmd.Flags().GetBool("json")
	formats, effectiveFormat, err := selectedRenderFormats(format)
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
	rendered, err := renderWorkspace(workspace, formats)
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

func selectedRenderFormats(format string) ([]string, string, error) {
	format = strings.TrimSpace(format)
	if format != "" {
		formats, err := expandRenderFormats(format)
		return formats, format, err
	}

	cfg, err := config.Load(selectedConfigPath())
	if err != nil {
		return nil, "", err
	}
	if len(cfg.RenderFormats) > 0 {
		joined := strings.Join(cfg.RenderFormats, ",")
		formats, err := expandRenderFormats(joined)
		return formats, strings.Join(formats, ","), err
	}
	formats, err := expandRenderFormats("all")
	return formats, "all", err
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
			return nil, fmt.Errorf("format must be markdown, mermaid, svg, png, excalidraw, all, or a comma list")
		}
		if !seen[part] {
			formats = append(formats, part)
			seen[part] = true
		}
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("format must be markdown, mermaid, svg, png, excalidraw, all, or a comma list")
	}
	return formats, nil
}

func isRenderFormat(format string) bool {
	switch format {
	case "markdown", "mermaid", "svg", "png", "excalidraw":
		return true
	default:
		return false
	}
}

func renderWorkspace(workspace string, formats []string) ([]string, error) {
	var rendered []string
	for _, format := range formats {
		filename, err := renderWorkspaceFormat(workspace, format)
		if err != nil {
			return rendered, err
		}
		rendered = append(rendered, filename)
	}
	return rendered, nil
}

func renderWorkspaceFormat(workspace string, format string) (string, error) {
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
		return arcagent.ExcalidrawFilename, arcagent.RenderExcalidraw(workspace)
	default:
		return "", fmt.Errorf("format must be markdown, mermaid, svg, png, excalidraw, all, or a comma list")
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
