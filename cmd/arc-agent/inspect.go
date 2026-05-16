package main

import (
	"encoding/json"
	"fmt"

	"github.com/ariel-frischer/arc-agent/pkg/arcagent"
	"github.com/spf13/cobra"
)

var inspectOptions = struct {
	noMermaid bool
	json      bool
}{}

var inspectCmd = &cobra.Command{
	Use:     "inspect <workspace>",
	Aliases: []string{"status"},
	Short:   "Summarize a design workspace and likely next action",
	Args:    cobra.ExactArgs(1),
	RunE:    runInspect,
}

func init() {
	inspectCmd.Flags().BoolVar(&inspectOptions.noMermaid, "no-mermaid", false, "skip Mermaid CLI syntax validation")
	inspectCmd.Flags().BoolVar(&inspectOptions.json, "json", false, "print machine-readable workspace status")
}

func runInspect(cmd *cobra.Command, args []string) error {
	report, err := arcagent.InspectWorkspace(args[0], arcagent.InspectionOptions{
		ValidationOptions: validationOptionsFromCommand(cmd),
	})
	jsonOutput, _ := cmd.Flags().GetBool("json")
	if err != nil {
		if jsonOutput {
			silenceCobraErrorOutput(cmd)
			if writeErr := writeInspectJSON(cmd, map[string]string{
				"workspace": args[0],
				"error":     err.Error(),
			}); writeErr != nil {
				return writeErr
			}
			return err
		}
		_, _ = fmt.Fprintln(cmd.ErrOrStderr(), err)
		return err
	}

	if jsonOutput {
		return writeInspectJSON(cmd, report)
	}
	return writeInspectHuman(cmd, report)
}

func writeInspectJSON(cmd *cobra.Command, value any) error {
	encoder := json.NewEncoder(cmd.OutOrStdout())
	encoder.SetIndent("", "  ")
	return encoder.Encode(value)
}

func writeInspectHuman(cmd *cobra.Command, report arcagent.WorkspaceInspection) error {
	out := cmd.OutOrStdout()
	if _, err := fmt.Fprintf(out, "workspace: %s\n", report.Workspace); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(out, "manifest: %s\n", report.StageCountSummary()); err != nil {
		return err
	}
	for _, stage := range report.Manifest.Stages {
		if _, err := fmt.Fprintf(out, "  - %s: %s -> %s\n", stage.Name, stage.Status, stage.Artifact); err != nil {
			return err
		}
	}
	if report.Validation.Valid {
		if _, err := fmt.Fprintln(out, "validation: valid"); err != nil {
			return err
		}
	} else {
		if _, err := fmt.Fprintf(out, "validation: invalid (%d failures)\n", len(report.Validation.Failures)); err != nil {
			return err
		}
		if _, err := fmt.Fprintln(out, "invalid artifacts:"); err != nil {
			return err
		}
		for _, failure := range report.Validation.Failures {
			if _, err := fmt.Fprintf(out, "  - %s: %s: %s\n", validationResultLocation(failure), failure.Rule, validationResultDetails(failure)); err != nil {
				return err
			}
		}
	}
	if _, err := fmt.Fprintln(out, "rendered outputs:"); err != nil {
		return err
	}
	for _, output := range report.RenderedOutputs {
		status := "missing"
		if output.Present {
			status = "present"
		}
		if _, err := fmt.Fprintf(out, "  - %s: %s\n", output.Filename, status); err != nil {
			return err
		}
	}
	if report.Resume.Stage == "" {
		if _, err := fmt.Fprintf(out, "resume: complete (%s)\n", report.Resume.Reason); err != nil {
			return err
		}
	} else if _, err := fmt.Fprintf(out, "resume: %s (%s)\n", report.Resume.Stage, report.Resume.Reason); err != nil {
		return err
	}
	_, err := fmt.Fprintf(out, "next: %s\n", report.NextAction)
	return err
}
