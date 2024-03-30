package main

import (
	"fmt"
	"os"
	"github.com/spf13/cobra"
	"github.com/youruser/patch-sorter/cmd"
)

func main() {
	rootCmd := cmd.GetRootCmd()
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
