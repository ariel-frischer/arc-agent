package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"gitlab.com/ariel-frischer/arc-agent/pkg/arcagent"
)

var validateCmd = &cobra.Command{
	Use:   "validate <path>",
	Short: "Validate a design artifact or workspace",
	Args:  cobra.ExactArgs(1),
	RunE:  runValidate,
}

func runValidate(cmd *cobra.Command, args []string) error {
	path := args[0]
	report, err := validatePath(path)
	if err != nil {
		_, _ = fmt.Fprintln(cmd.ErrOrStderr(), err)
		return err
	}

	if report.Valid() {
		_, err := fmt.Fprintf(cmd.OutOrStdout(), "valid: %s\n", path)
		return err
	}

	for _, result := range report.Results {
		if result.Status != arcagent.ValidationFail {
			continue
		}
		if _, err := fmt.Fprintf(
			cmd.ErrOrStderr(),
			"invalid: %s: %s: %s\n",
			result.Artifact,
			result.Rule,
			result.Message,
		); err != nil {
			return err
		}
	}
	return fmt.Errorf("validation failed for %s", path)
}

func validatePath(path string) (arcagent.ValidationReport, error) {
	info, err := os.Stat(path)
	if os.IsNotExist(err) {
		return arcagent.ValidationReport{}, fmt.Errorf("%s does not exist", path)
	}
	if err != nil {
		return arcagent.ValidationReport{}, fmt.Errorf("stat %s: %w", path, err)
	}
	if info.IsDir() {
		return arcagent.ValidateWorkspace(path)
	}
	return arcagent.ValidateFile(path)
}
