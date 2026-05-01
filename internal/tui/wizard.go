package tui

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
	"github.com/pogo/spring-cli/internal/api"
)

var (
	green = lipgloss.Color("#8a9e6f")
	gray  = lipgloss.Color("#888888")
	dim   = lipgloss.Color("#555555")
)

var (
	groupIDRe    = regexp.MustCompile(`^[a-z][a-z0-9]*(\.[a-z][a-z0-9]*)*$`)
	artifactIDRe = regexp.MustCompile(`^[a-z][a-z0-9\-]*$`)
)

func Theme() *huh.Theme {
	t := huh.ThemeBase()

	t.Focused.Base = t.Focused.Base.BorderForeground(green)
	t.Focused.Title = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FFFDF5"))
	t.Focused.Description = lipgloss.NewStyle().Foreground(gray)
	t.Focused.SelectSelector = lipgloss.NewStyle().Foreground(green).SetString("❯ ")
	t.Focused.SelectedOption = lipgloss.NewStyle().Foreground(green)
	t.Focused.MultiSelectSelector = lipgloss.NewStyle().Foreground(green).SetString("❯ ")
	t.Focused.SelectedPrefix = lipgloss.NewStyle().Foreground(green).SetString("◆ ")
	t.Focused.UnselectedPrefix = lipgloss.NewStyle().Foreground(dim).SetString("◇ ")
	t.Focused.TextInput.Cursor = lipgloss.NewStyle().Foreground(green)
	t.Focused.TextInput.Prompt = lipgloss.NewStyle().Foreground(green).SetString("❯ ")

	t.Blurred.Title = lipgloss.NewStyle().Foreground(gray)
	t.Blurred.SelectSelector = lipgloss.NewStyle().SetString("  ")
	t.Blurred.MultiSelectSelector = lipgloss.NewStyle().SetString("  ")
	t.Blurred.SelectedPrefix = lipgloss.NewStyle().Foreground(green).SetString("◆ ")
	t.Blurred.UnselectedPrefix = lipgloss.NewStyle().Foreground(dim).SetString("◇ ")

	return t
}

func Banner() {
	leaf := lipgloss.NewStyle().Foreground(green).Bold(true).Render("◆")
	title := lipgloss.NewStyle().Bold(true).Render(" spring-cli ")
	sub := lipgloss.NewStyle().Foreground(gray).Render("Spring Boot project generator")
	fmt.Printf("\n  %s%s%s\n\n", leaf, title, sub)
}

// Run runs the interactive wizard in two phases so package name can be auto-derived
// from group + artifact before the user confirms it.
func Run(meta *api.Metadata, snapshots bool) (api.ProjectOptions, error) {
	opts := api.ProjectOptions{
		Type:        meta.Type.Default,
		Language:    meta.Language.Default,
		BootVersion: stripReleaseSuffix(meta.BootVersion.Default),
		GroupID:     meta.GroupID.Default,
		ArtifactID:  meta.ArtifactID.Default,
		Name:        meta.Name.Default,
		Description: meta.Description.Default,
		PackageName: meta.PackageName.Default,
		Packaging:   meta.Packaging.Default,
		JavaVersion: meta.JavaVersion.Default,
	}
	opts.OutputDir = opts.ArtifactID

	bootVersions := filterStableVersions(meta.BootVersion.Values, snapshots)

	// Phase 1 — project type + coordinates (needed to auto-derive package name).
	phase1 := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Project type").
				Options(selectOptions(meta.Type.Values)...).
				Value(&opts.Type),
			huh.NewSelect[string]().
				Title("Language").
				Options(selectOptions(meta.Language.Values)...).
				Value(&opts.Language),
			huh.NewSelect[string]().
				Title("Spring Boot version").
				Options(bootVersionOptions(bootVersions)...).
				Value(&opts.BootVersion),
		),
		huh.NewGroup(
			huh.NewInput().
				Title("Group ID").
				Placeholder("com.example").
				Value(&opts.GroupID).
				Validate(validateGroupID),
			huh.NewInput().
				Title("Artifact ID").
				Placeholder("demo").
				Value(&opts.ArtifactID).
				Validate(validateArtifactID),
		),
	).WithTheme(Theme()).WithShowHelp(true)

	if err := phase1.Run(); err != nil {
		return opts, err
	}

	// Auto-derive package name and output dir from what the user just entered.
	opts.PackageName = derivePackageName(opts.GroupID, opts.ArtifactID)
	opts.Name = opts.ArtifactID
	opts.OutputDir = opts.ArtifactID

	// Phase 2 — rest of metadata + build config + dependencies.
	phase2 := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("Name").
				Value(&opts.Name).
				Validate(required),
			huh.NewInput().
				Title("Description").
				Value(&opts.Description),
			huh.NewInput().
				Title("Package name").
				Description("auto-derived · edit if needed").
				Value(&opts.PackageName).
				Validate(validatePackageName),
		),
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Packaging").
				Options(selectOptions(meta.Packaging.Values)...).
				Value(&opts.Packaging),
			huh.NewSelect[string]().
				Title("Java version").
				Options(idOptions(meta.JavaVersion.Values)...).
				Value(&opts.JavaVersion),
		),
		huh.NewGroup(
			huh.NewMultiSelect[string]().
				Title("Dependencies").
				Description("↑↓ navigate  ·  space select  ·  type to filter").
				Options(depOptions(meta.Dependencies.Values)...).
				Value(&opts.Deps).
				Height(14),
		),
		huh.NewGroup(
			huh.NewInput().
				Title("Output directory").
				Value(&opts.OutputDir).
				Validate(required),
		),
	).WithTheme(Theme()).WithShowHelp(true)

	if err := phase2.Run(); err != nil {
		return opts, err
	}
	return opts, nil
}

func PrintSuccess(opts api.ProjectOptions) {
	check := lipgloss.NewStyle().Foreground(green).Bold(true).Render("◆")
	labelS := lipgloss.NewStyle().Foreground(gray)
	boldS := lipgloss.NewStyle().Bold(true)

	fmt.Printf("\n  %s  %s\n\n", check, boldS.Render("Project generated!"))

	runner := "mvnw"
	if strings.Contains(opts.Type, "gradle") {
		runner = "gradlew"
	}

	fmt.Printf("  %s\n", labelS.Render("Next steps ─────────────────────────"))
	fmt.Printf("  %s %s\n", labelS.Render("$"), boldS.Render("cd "+opts.OutputDir))
	fmt.Printf("  %s %s\n\n", labelS.Render("$"), boldS.Render("./"+runner+" spring-boot:run"))
}

// --- helpers ---

func selectOptions(vals []api.SelectOption) []huh.Option[string] {
	opts := make([]huh.Option[string], len(vals))
	for i, v := range vals {
		opts[i] = huh.NewOption(v.Name, v.ID)
	}
	return opts
}

func idOptions(vals []api.SelectOption) []huh.Option[string] {
	opts := make([]huh.Option[string], len(vals))
	for i, v := range vals {
		opts[i] = huh.NewOption(v.ID, v.ID)
	}
	return opts
}

// bootVersionOptions formats labels like the start.spring.io website and strips
// the legacy .RELEASE suffix from values so Maven can resolve the artifact.
func bootVersionOptions(vals []api.SelectOption) []huh.Option[string] {
	opts := make([]huh.Option[string], len(vals))
	for i, v := range vals {
		opts[i] = huh.NewOption(formatBootVersion(v.ID), stripReleaseSuffix(v.ID))
	}
	return opts
}

// formatBootVersion converts metadata IDs to human-readable labels:
//
//	4.0.6.RELEASE       → 4.0.6
//	4.1.0.BUILD-SNAPSHOT → 4.1.0 (SNAPSHOT)
//	4.1.0.RC1           → 4.1.0 (RC1)
//	4.1.0.M2            → 4.1.0 (M2)
func formatBootVersion(id string) string {
	s := id
	if strings.HasSuffix(s, ".RELEASE") {
		return strings.TrimSuffix(s, ".RELEASE")
	}
	if i := strings.Index(s, ".BUILD-SNAPSHOT"); i != -1 {
		return s[:i] + " (SNAPSHOT)"
	}
	if i := strings.Index(s, "-SNAPSHOT"); i != -1 {
		return s[:i] + " (SNAPSHOT)"
	}
	if i := strings.LastIndex(s, ".RC"); i != -1 {
		return s[:i] + " (" + s[i+1:] + ")"
	}
	if i := strings.LastIndex(s, ".M"); i != -1 {
		return s[:i] + " (" + s[i+1:] + ")"
	}
	return s
}

// stripReleaseSuffix removes .RELEASE so the value sent to start.spring.io
// matches what Maven Central actually publishes (Spring Boot 3+ dropped the suffix).
func stripReleaseSuffix(id string) string {
	return strings.TrimSuffix(id, ".RELEASE")
}

func depOptions(cats []api.DependencyCategory) []huh.Option[string] {
	var opts []huh.Option[string]
	for _, cat := range cats {
		for _, dep := range cat.Values {
			label := fmt.Sprintf("%-32s %s", dep.Name, lipgloss.NewStyle().Foreground(dim).Render(cat.Name))
			opts = append(opts, huh.NewOption(label, dep.ID))
		}
	}
	return opts
}

func filterStableVersions(vals []api.SelectOption, includeSnapshots bool) []api.SelectOption {
	if includeSnapshots {
		return vals
	}
	var out []api.SelectOption
	for _, v := range vals {
		if !strings.Contains(v.ID, "SNAPSHOT") && !strings.Contains(v.ID, ".RC") && !strings.Contains(v.ID, ".M") {
			out = append(out, v)
		}
	}
	if len(out) == 0 {
		return vals
	}
	return out
}

func derivePackageName(groupID, artifactID string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(artifactID) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	artifact := b.String()
	if artifact == "" {
		artifact = "app"
	}
	return groupID + "." + artifact
}

// --- validators ---

func validateGroupID(s string) error {
	if !groupIDRe.MatchString(s) {
		return errors.New("use lowercase reverse-domain format: com.example")
	}
	return nil
}

func validateArtifactID(s string) error {
	if !artifactIDRe.MatchString(s) {
		return errors.New("lowercase letters, numbers, hyphens only (e.g. my-service)")
	}
	return nil
}

func validatePackageName(s string) error {
	if !groupIDRe.MatchString(s) {
		return errors.New("use valid Java package format: com.example.app")
	}
	return nil
}

func required(s string) error {
	if strings.TrimSpace(s) == "" {
		return errors.New("required")
	}
	return nil
}
