//go:build dev

package main

import "github.com/spf13/cobra"

func addDevCommands(cmd *cobra.Command) {
	cmd.AddCommand(benchmarkCmd)
}
