package cmd

import "github.com/spf13/cobra"

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize a Spring Boot project in the current directory",
	RunE: func(cmd *cobra.Command, args []string) error {
		if flagOutput == "" {
			flagOutput = "."
		}
		return runCreate(cmd, args)
	},
}

func init() {
	registerProjectFlags(initCmd)
}
