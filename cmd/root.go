package cmd

import (
	"github.com/spf13/cobra"
)

func GetRootCmd() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "patch-sorter",
		Short: "Organize and filter code patch files by author, file, and commit message",
		Long:  `patch-sorter is a CLI tool to group, filter, and export code patches to ease code review and collaboration.`,
	}
	// Add group/filter/export commands here in future
	return rootCmd
}
