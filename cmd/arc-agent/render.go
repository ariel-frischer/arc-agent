package main

import (
	"fmt"

	"github.com/spf13/cobra"
	"gitlab.com/ariel-frischer/arc-agent/pkg/arcagent"
)

var renderFormat string

var renderCmd = &cobra.Command{
	Use:   "render <workspace>",
	Short: "Render validated design outputs",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return runRender(cmd, args, renderFormat)
	},
}

func init() {
	renderCmd.Flags().StringVar(&renderFormat, "format", "all", "output format: markdown, mermaid, or all (default all)")
}

func runRender(cmd *cobra.Command, args []string, format string) error {
	workspace := args[0]
	if format == "" {
		format = "all"
	}
	if err := renderWorkspace(workspace, format); err != nil {
		_, _ = fmt.Fprintln(cmd.ErrOrStderr(), err)
		return err
	}
	_, err := fmt.Fprintf(cmd.OutOrStdout(), "rendered %s: %s\n", format, workspace)
	return err
}

func renderWorkspace(workspace string, format string) error {
	switch format {
	case "markdown":
		return arcagent.RenderMarkdown(workspace)
	case "mermaid":
		return arcagent.RenderMermaid(workspace)
	case "all":
		if err := arcagent.RenderMarkdown(workspace); err != nil {
			return err
		}
		return arcagent.RenderMermaid(workspace)
	default:
		return fmt.Errorf("format must be markdown, mermaid, or all")
	}
}
