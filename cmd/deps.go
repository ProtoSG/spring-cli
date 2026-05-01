package cmd

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/huh/spinner"
	"github.com/charmbracelet/lipgloss"
	"github.com/ProtoSG/spring-cli/internal/api"
	"github.com/ProtoSG/spring-cli/internal/tui"
	"github.com/spf13/cobra"
)

var depsCmd = &cobra.Command{
	Use:   "deps",
	Short: "List available Spring Boot dependencies",
	RunE:  runDeps,
}

var flagSearch string

func init() {
	depsCmd.Flags().StringVarP(&flagSearch, "search", "s", "", "Filter by name or ID")
}

func runDeps(_ *cobra.Command, _ []string) error {
	client := api.NewClient()
	tui.Banner()

	var meta *api.Metadata
	var fetchErr error
	if err := spinner.New().
		Title("  Fetching dependencies from start.spring.io...").
		Action(func() { meta, fetchErr = client.FetchMetadata() }).
		Run(); err != nil {
		return err
	}
	if fetchErr != nil {
		return fetchErr
	}

	search := strings.ToLower(flagSearch)

	catStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#6DB33F"))
	idStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#888888"))
	nameStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#FFFDF5"))
	descStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#555555")).Italic(true)

	fmt.Println()
	for _, cat := range meta.Dependencies.Values {
		var rows []api.Dependency
		for _, dep := range cat.Values {
			if search != "" &&
				!strings.Contains(strings.ToLower(dep.ID), search) &&
				!strings.Contains(strings.ToLower(dep.Name), search) {
				continue
			}
			rows = append(rows, dep)
		}
		if len(rows) == 0 {
			continue
		}

		fmt.Printf("  %s\n", catStyle.Render(cat.Name))
		for _, dep := range rows {
			fmt.Printf("  %s  %s\n",
				idStyle.Render(fmt.Sprintf("%-30s", dep.ID)),
				nameStyle.Render(dep.Name),
			)
			if dep.Description != "" {
				fmt.Printf("  %s  %s\n",
					idStyle.Render(fmt.Sprintf("%-30s", "")),
					descStyle.Render(dep.Description),
				)
			}
		}
		fmt.Println()
	}
	return nil
}
