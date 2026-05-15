package main

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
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
	renderCmd.Flags().StringVar(&renderOptions.format, "format", "all", "output format: markdown, mermaid, or all (default all)")
	renderCmd.Flags().BoolVar(&renderOptions.json, "json", false, "print machine-readable render outcome")
}

func runRender(cmd *cobra.Command, args []string, format string) error {
	workspace := args[0]
	if format == "" {
		format = "all"
	}
	rendered, err := renderWorkspace(workspace, format)
	jsonOutput, _ := cmd.Flags().GetBool("json")
	if err != nil {
		if jsonOutput {
			silenceCobraErrorOutput(cmd)
			if writeErr := writeRenderJSON(cmd, renderJSONOutcome{
				Workspace: workspace,
				Format:    format,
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
			Format:    format,
			Rendered:  rendered,
		})
	}
	_, err = fmt.Fprintf(cmd.OutOrStdout(), "rendered %s: %s\n", format, workspace)
	return err
}

func renderWorkspace(workspace string, format string) ([]string, error) {
	switch format {
	case "markdown":
		if err := arcagent.RenderMarkdown(workspace); err != nil {
			return nil, err
		}
		return []string{arcagent.MarkdownFilename}, nil
	case "mermaid":
		if err := arcagent.RenderMermaid(workspace); err != nil {
			return nil, err
		}
		return []string{arcagent.MermaidFilename}, nil
	case "all":
		if err := arcagent.RenderMarkdown(workspace); err != nil {
			return nil, err
		}
		if err := arcagent.RenderMermaid(workspace); err != nil {
			return []string{arcagent.MarkdownFilename}, err
		}
		return []string{arcagent.MarkdownFilename, arcagent.MermaidFilename}, nil
	default:
		return nil, fmt.Errorf("format must be markdown, mermaid, or all")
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
