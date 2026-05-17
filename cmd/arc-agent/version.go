package main

import (
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"

	"github.com/ariel-frischer/arc-agent/internal/version"
	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var versionPlain bool

var versionCmd = &cobra.Command{
	Use:     "version",
	Aliases: []string{"v"},
	Short:   "Display version information",
	RunE: func(cmd *cobra.Command, args []string) error {
		if versionPlain {
			return printPlainVersion(os.Stdout)
		}
		return printPrettyVersion(os.Stdout)
	},
}

func init() {
	versionCmd.Flags().BoolVar(&versionPlain, "plain", false, "Plain output without formatting")
}

func printPlainVersion(out io.Writer) error {
	if _, err := fmt.Fprintf(out, "arc-agent %s\n", version.DisplayVersion()); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(out, "commit: %s\n", version.Commit); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(out, "built: %s\n", version.BuildDate); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(out, "go: %s\n", runtime.Version()); err != nil {
		return err
	}
	_, err := fmt.Fprintf(out, "platform: %s/%s\n", runtime.GOOS, runtime.GOARCH)
	return err
}

func printPrettyVersion(out io.Writer) error {
	cyan := color.New(color.FgCyan, color.Bold).SprintFunc()
	dim := color.New(color.Faint).SprintFunc()
	white := color.New(color.FgWhite, color.Bold).SprintFunc()
	yellow := color.New(color.FgYellow).SprintFunc()

	if _, err := fmt.Fprintln(out); err != nil {
		return err
	}
	if err := printLogo(out, cyan); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(out); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(out, dim("  arc-agent — Software engineering system design CLI that generates validated architecture docs and Mermaid diagrams")); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(out); err != nil {
		return err
	}

	info := []struct {
		label string
		value string
	}{
		{"Version", version.DisplayVersion()},
		{"Commit", truncateCommit(version.Commit)},
		{"Built", version.BuildDate},
		{"Go", runtime.Version()},
		{"Platform", fmt.Sprintf("%s/%s", runtime.GOOS, runtime.GOARCH)},
	}

	boxWidth := 44
	topLeft, topRight := "╭", "╮"
	bottomLeft, bottomRight := "╰", "╯"
	horizontal, vertical := "─", "│"

	if _, err := fmt.Fprintln(out, topLeft+strings.Repeat(horizontal, boxWidth-2)+topRight); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(out, vertical+strings.Repeat(" ", boxWidth-2)+vertical); err != nil {
		return err
	}
	for _, item := range info {
		label := yellow(fmt.Sprintf("%10s", item.label))
		value := white(item.value)
		contentLen := 2 + 2 + 10 + 2 + len(item.value)
		padding := boxWidth - 2 - contentLen
		if padding < 0 {
			padding = 0
		}
		if _, err := fmt.Fprintln(out, vertical+" "+fmt.Sprintf("  %s  %s", label, value)+strings.Repeat(" ", padding)+" "+vertical); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintln(out, vertical+strings.Repeat(" ", boxWidth-2)+vertical); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(out, bottomLeft+strings.Repeat(horizontal, boxWidth-2)+bottomRight); err != nil {
		return err
	}
	_, err := fmt.Fprintln(out)
	return err
}

func truncateCommit(commit string) string {
	if len(commit) > 8 {
		return commit[:8]
	}
	return commit
}
