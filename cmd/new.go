package cmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/huh/spinner"
	"github.com/ProtoSG/spring-cli/internal/api"
	"github.com/ProtoSG/spring-cli/internal/tui"
	"github.com/spf13/cobra"
)

var newCmd = &cobra.Command{
	Use:   "new",
	Short: "Create a new Spring Boot project",
	RunE: func(cmd *cobra.Command, args []string) error {
		if flagOutput == "" && flagArtifactID != "" {
			flagOutput = flagArtifactID
		}
		return runCreate(cmd, args)
	},
}

// Flags shared between new and init.
var (
	flagType        string
	flagLanguage    string
	flagBootVersion string
	flagGroupID     string
	flagArtifactID  string
	flagName        string
	flagDescription string
	flagPackageName string
	flagPackaging   string
	flagJavaVersion string
	flagDeps        []string
	flagOutput      string
	flagYes         bool
	flagForce       bool
)

func registerProjectFlags(cmd *cobra.Command) {
	cmd.Flags().StringVar(&flagType, "type", "", "Project type (maven-project, gradle-project, gradle-project-kotlin)")
	cmd.Flags().StringVar(&flagLanguage, "language", "", "Language (java, kotlin, groovy)")
	cmd.Flags().StringVar(&flagBootVersion, "boot-version", "", "Spring Boot version")
	cmd.Flags().StringVar(&flagGroupID, "group-id", "", "Group ID")
	cmd.Flags().StringVar(&flagArtifactID, "artifact-id", "", "Artifact ID")
	cmd.Flags().StringVar(&flagName, "name", "", "Project name")
	cmd.Flags().StringVar(&flagDescription, "description", "", "Project description")
	cmd.Flags().StringVar(&flagPackageName, "package-name", "", "Base package name")
	cmd.Flags().StringVar(&flagPackaging, "packaging", "", "Packaging (jar, war)")
	cmd.Flags().StringVar(&flagJavaVersion, "java-version", "", "Java version")
	cmd.Flags().StringSliceVar(&flagDeps, "deps", nil, "Dependency IDs, comma-separated (e.g. web,data-jpa,lombok)")
	cmd.Flags().StringVarP(&flagOutput, "output", "o", "", "Output directory")
	cmd.Flags().BoolVarP(&flagYes, "yes", "y", false, "Skip confirmation")
	cmd.Flags().BoolVarP(&flagForce, "force", "f", false, "Overwrite existing output directory without asking")
}

func init() {
	registerProjectFlags(newCmd)
}

func runCreate(_ *cobra.Command, _ []string) error {
	client := api.NewClient()
	tui.Banner()

	var meta *api.Metadata
	var fetchErr error

	if !flagNoCache {
		if cached, ok := api.LoadCache(); ok {
			meta = cached
			fmt.Printf("  %s\n\n", lipglossGray("Using cached metadata (--no-cache to refresh)"))
		}
	}

	if meta == nil {
		if err := spinner.New().
			Title("  Fetching metadata from start.spring.io...").
			Action(func() { meta, fetchErr = client.FetchMetadata() }).
			Run(); err != nil {
			return err
		}
		if fetchErr != nil {
			return fmt.Errorf("fetch metadata: %w", fetchErr)
		}
		api.SaveCache(meta)
	}

	fmt.Println()

	var opts api.ProjectOptions
	var err error

	if isNonInteractive() {
		opts = buildFromFlags(meta)
	} else {
		opts, err = tui.Run(meta, flagSnapshots)
		if err != nil {
			if errors.Is(err, huh.ErrUserAborted) {
				fmt.Println("\n  Cancelled.")
				return nil
			}
			return err
		}
	}

	// Resolve output dir to absolute path.
	if !filepath.IsAbs(opts.OutputDir) {
		if abs, err := filepath.Abs(opts.OutputDir); err == nil {
			opts.OutputDir = abs
		}
	}

	// Conflict check.
	if !flagForce {
		if entries, err := os.ReadDir(opts.OutputDir); err == nil && len(entries) > 0 {
			var overwrite bool
			err := huh.NewConfirm().
				Title(fmt.Sprintf("  '%s' already exists and is not empty", filepath.Base(opts.OutputDir))).
				Description("Existing files may be overwritten.").
				Affirmative("Overwrite").
				Negative("Cancel").
				Value(&overwrite).
				WithTheme(tui.Theme()).
				Run()
			if err != nil || !overwrite {
				fmt.Println("  Cancelled.")
				return nil
			}
		}
	}

	fmt.Println()

	var genErr error
	if err := spinner.New().
		Title("  Generating project...").
		Action(func() { genErr = client.GenerateProject(opts) }).
		Run(); err != nil {
		return err
	}
	if genErr != nil {
		return fmt.Errorf("generate: %w", genErr)
	}

	tui.PrintSuccess(opts)
	return nil
}

func isNonInteractive() bool {
	return flagGroupID != "" && flagArtifactID != ""
}

func buildFromFlags(meta *api.Metadata) api.ProjectOptions {
	opts := api.ProjectOptions{
		Type:        orDefault(flagType, meta.Type.Default),
		Language:    orDefault(flagLanguage, meta.Language.Default),
		BootVersion: strings.TrimSuffix(orDefault(flagBootVersion, meta.BootVersion.Default), ".RELEASE"),
		GroupID:     orDefault(flagGroupID, meta.GroupID.Default),
		ArtifactID:  orDefault(flagArtifactID, meta.ArtifactID.Default),
		Name:        orDefault(flagName, meta.Name.Default),
		Description: orDefault(flagDescription, meta.Description.Default),
		PackageName: orDefault(flagPackageName, meta.PackageName.Default),
		Packaging:   orDefault(flagPackaging, meta.Packaging.Default),
		JavaVersion: orDefault(flagJavaVersion, meta.JavaVersion.Default),
		Deps:        flagDeps,
		OutputDir:   flagOutput,
	}
	if opts.OutputDir == "" {
		opts.OutputDir = opts.ArtifactID
	}
	return opts
}

func orDefault(val, def string) string {
	if val != "" {
		return val
	}
	return def
}
