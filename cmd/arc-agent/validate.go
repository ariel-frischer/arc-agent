package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/ariel-frischer/arc-agent/pkg/arcagent"
	"github.com/spf13/cobra"
)

var validateOptions validateCommandOptions

type validateCommandOptions struct {
	noMermaid bool
	json      bool
}

var validateCmd = &cobra.Command{
	Use:   "validate <path>",
	Short: "Validate a design artifact or workspace",
	Args:  cobra.ExactArgs(1),
	RunE:  runValidate,
}

func init() {
	validateCmd.Flags().BoolVar(&validateOptions.noMermaid, "no-mermaid", false, "skip Mermaid CLI syntax validation")
	validateCmd.Flags().BoolVar(&validateOptions.json, "json", false, "print machine-readable validation report")
}

func runValidate(cmd *cobra.Command, args []string) error {
	path := args[0]
	report, err := validatePath(path, validationOptionsFromCommand(cmd))
	jsonOutput, _ := cmd.Flags().GetBool("json")
	if err != nil {
		if jsonOutput {
			silenceCobraErrorOutput(cmd)
			if writeErr := writeValidateJSON(cmd, validateJSONReport{Path: path, Valid: false, Error: err.Error()}); writeErr != nil {
				return writeErr
			}
			return err
		}
		_, _ = fmt.Fprintln(cmd.ErrOrStderr(), err)
		return err
	}

	if jsonOutput {
		if writeErr := writeValidateJSON(cmd, newValidateJSONReport(path, report)); writeErr != nil {
			return writeErr
		}
		if !report.Valid() {
			silenceCobraErrorOutput(cmd)
			return fmt.Errorf("validation failed for %s", path)
		}
		return nil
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
			validationResultLocation(result),
			result.Rule,
			validationResultDetails(result),
		); err != nil {
			return err
		}
	}
	return fmt.Errorf("validation failed for %s", path)
}

func validationResultLocation(result arcagent.ValidationResult) string {
	if result.Path != "" {
		return result.Path
	}
	return result.Artifact
}

func validationResultDetails(result arcagent.ValidationResult) string {
	details := result.Message
	if result.Field != "" {
		details += "; field: " + result.Field
	}
	if result.Expected != "" {
		details += "; expected: " + result.Expected
	}
	if result.Hint != "" {
		details += "; repair hint: " + result.Hint
	}
	return details
}

type validateJSONReport struct {
	Path    string                 `json:"path"`
	Valid   bool                   `json:"valid"`
	Results []validationJSONResult `json:"results,omitempty"`
	Error   string                 `json:"error,omitempty"`
}

type validationJSONResult struct {
	Status   string `json:"status"`
	Artifact string `json:"artifact,omitempty"`
	Path     string `json:"path,omitempty"`
	Rule     string `json:"rule,omitempty"`
	Field    string `json:"field,omitempty"`
	Expected string `json:"expected,omitempty"`
	Message  string `json:"message,omitempty"`
	Hint     string `json:"hint,omitempty"`
}

func newValidateJSONReport(path string, report arcagent.ValidationReport) validateJSONReport {
	results := make([]validationJSONResult, 0, len(report.Results))
	for _, result := range report.Results {
		results = append(results, validationJSONResult{
			Status:   result.Status,
			Artifact: result.Artifact,
			Path:     result.Path,
			Rule:     result.Rule,
			Field:    result.Field,
			Expected: result.Expected,
			Message:  result.Message,
			Hint:     result.Hint,
		})
	}
	return validateJSONReport{
		Path:    path,
		Valid:   report.Valid(),
		Results: results,
	}
}

func writeValidateJSON(cmd *cobra.Command, report validateJSONReport) error {
	encoder := json.NewEncoder(cmd.OutOrStdout())
	encoder.SetIndent("", "  ")
	return encoder.Encode(report)
}

func silenceCobraErrorOutput(cmd *cobra.Command) {
	cmd.SilenceUsage = true
	cmd.SilenceErrors = true
}

func validatePath(path string, options arcagent.ValidationOptions) (arcagent.ValidationReport, error) {
	info, err := os.Stat(path)
	if os.IsNotExist(err) {
		return arcagent.ValidationReport{}, fmt.Errorf("%s does not exist", path)
	}
	if err != nil {
		return arcagent.ValidationReport{}, fmt.Errorf("stat %s: %w", path, err)
	}
	if info.IsDir() {
		return arcagent.ValidateWorkspaceWithOptions(path, options)
	}
	return arcagent.ValidateFileWithOptions(path, options)
}

func validationOptionsFromCommand(cmd *cobra.Command) arcagent.ValidationOptions {
	noMermaid, _ := cmd.Flags().GetBool("no-mermaid")
	if noMermaid {
		return arcagent.ValidationOptions{MermaidValidation: arcagent.MermaidValidationOptional}
	}
	return arcagent.ValidationOptions{}
}
