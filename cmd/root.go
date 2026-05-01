package cmd

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
)

var (
	flagNoCache   bool
	flagSnapshots bool
)

var rootCmd = &cobra.Command{
	Use:     "spring-cli",
	Short:   "Create Spring Boot projects from the terminal",
	Long:    "Interactive CLI for generating Spring Boot projects via start.spring.io.",
	Version: "1.0.0",
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.PersistentFlags().BoolVar(&flagNoCache, "no-cache", false, "Skip metadata disk cache")
	rootCmd.PersistentFlags().BoolVarP(&flagSnapshots, "snapshots", "S", false, "Include SNAPSHOT and RC versions")

	rootCmd.AddCommand(newCmd)
	rootCmd.AddCommand(initCmd)
	rootCmd.AddCommand(depsCmd)
}

func lipglossGray(s string) string {
	return lipgloss.NewStyle().Foreground(lipgloss.Color("#888888")).Render(s)
}
