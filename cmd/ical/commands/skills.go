package commands

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	ical "github.com/BRO3886/ical"
	"github.com/BRO3886/ical/internal/skills"
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/x/term"
	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var skillsAgentFlag string

var skillsCmd = &cobra.Command{
	Use:   "skills",
	Short: "Manage AI agent skills for ical",
	Long: `Install, uninstall, and check the status of the ical agent skill.

The ical skill teaches AI coding agents (Claude Code, Codex CLI, etc.)
how to use ical effectively. It includes command references, date parsing
docs, and usage examples.`,
}

func init() {
	rootCmd.AddCommand(skillsCmd)
}

// --- skills install ---

var skillsInstallDryRun bool

var skillsInstallCmd = &cobra.Command{
	Use:   "install",
	Short: "Install ical skill for AI agents",
	Long: `Installs the ical agent skill to the selected AI agent's skill directory.

Supported agents:
  claude    → ~/.claude/skills/ical-cli/    (Claude Code, Copilot, Cursor, OpenCode, Augment)
  codex     → ~/.agents/skills/ical-cli/    (Codex CLI, Copilot, Windsurf, OpenCode, Augment)
  openclaw  → ~/.openclaw/skills/ical-cli/  (OpenClaw)

--agent codex and --agent others share one directory. Reinstalling replaces
the entire directory for all agents that use it. Back up local edits first.
To protect existing installations, scripts must pass --agent others instead
of --agent codex to replace the shared copy.

Codex may also load a separate old copy at ~/.codex/skills/ical-cli/.
Once you confirm that the shared copy works, move any separate old copy
outside all skill directories. ical never moves or removes a separate copy.

Without --agent, ical shows a picker in a terminal. Otherwise, it detects agents
by their home directories and defaults to Claude Code if it finds none.

The skill files are documentation (SKILL.md + reference pages) that teach AI
agents how to invoke ical. They contain the same information published at
https://ical.sidv.dev/docs — use --dry-run to preview what will be written.`,
	RunE: runSkillsInstall,
}

func init() {
	skillsInstallCmd.Flags().StringVar(&skillsAgentFlag, "agent", "", "Agent target: claude, codex, openclaw, others, or all")
	skillsInstallCmd.Flags().BoolVar(&skillsInstallDryRun, "dry-run", false, "Preview what would be installed without writing anything")
	skillsCmd.AddCommand(skillsInstallCmd)
}

func runSkillsInstall(cmd *cobra.Command, args []string) error {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("failed to get home directory: %w", err)
	}

	allTargets := skills.DefaultTargets(homeDir)
	targets, err := resolveTargets(allTargets, skillsAgentFlag, homeDir, "install")
	if err != nil {
		return err
	}
	if len(targets) == 0 {
		return nil // user cancelled
	}

	_, blocked := checkCodexUpgrade(skillsAgentFlag, targets[0])
	if skillsInstallDryRun {
		return printDryRun(cmd.OutOrStdout(), ical.EmbeddedSkills, targets, homeDir, blocked)
	}
	if blocked != nil {
		return blocked
	}

	// Show disclaimer and ask for confirmation (interactive only).
	// Non-interactive invocations (piped stdin, --agent in CI) skip this
	// intentionally so scripts and agents can install without blocking.
	if isInteractive() {
		if !confirmInstall(targets, homeDir) {
			fmt.Println("Cancelled.")
			return nil
		}
	}

	return installToTargets(ical.EmbeddedSkills, targets, homeDir)
}

// confirmInstall shows a disclaimer about what skills install does and asks
// for explicit confirmation. Returns true if the user agrees.
func confirmInstall(targets []skills.AgentTarget, homeDir string) bool {
	cyan := color.New(color.FgCyan)
	cyan.Println("\nThe skill files are documentation that teaches AI agents how to use ical.")
	cyan.Println("They contain the same content published at https://ical.sidv.dev/docs")
	fmt.Println("\nInstallation plan:")
	for _, t := range targets {
		fmt.Printf("  • %s\n", installAction(t, homeDir))
	}
	fmt.Println("\nUse --dry-run to preview the exact files without writing anything.")
	return confirmSkillAction("Proceed with installation?")
}

func confirmSkillAction(title string) bool {
	var confirm bool
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewConfirm().
				Title(title).
				Value(&confirm),
		),
	).WithTheme(huh.ThemeCatppuccin())

	if err := form.Run(); err != nil {
		return false
	}
	return confirm
}

func installAction(target skills.AgentTarget, homeDir string) string {
	path := skills.SkillDir(target)
	display := skills.DisplayPath(path, homeDir)
	if _, err := os.Lstat(path); os.IsNotExist(err) {
		return "Create " + display + " for " + target.Name
	}
	return fmt.Sprintf("Replace %s for %s. Back up local edits first.", display, target.Name)
}

// printDryRun lists the files that would be written without actually writing them.
func printDryRun(out io.Writer, embeddedFS fs.FS, targets []skills.AgentTarget, homeDir string, blocked error) error {
	cyan := color.New(color.FgCyan, color.Bold)
	cyan.Fprintln(out, "Dry run — no files will be written.")
	fmt.Fprintln(out)

	// Collect embedded file paths
	var files []string
	err := fs.WalkDir(embeddedFS, "skills/ical-cli", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			rel, _ := filepath.Rel("skills/ical-cli", path)
			files = append(files, rel)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("failed to walk embedded skills: %w", err)
	}

	for _, t := range targets {
		fmt.Fprintln(out, installAction(t, homeDir))
		for _, f := range files {
			fmt.Fprintf(out, "  %s\n", f)
		}
		fmt.Fprintf(out, "  %s\n\n", skills.VersionFileName)
	}

	fmt.Fprintln(out, "These are the same docs published at https://ical.sidv.dev/docs")
	if blocked != nil {
		fmt.Fprintf(out, "Installation blocked: %v\n", blocked)
	} else {
		fmt.Fprintln(out, "Run without --dry-run to install.")
	}
	return nil
}

func installToTargets(embeddedFS fs.FS, targets []skills.AgentTarget, homeDir string) error {
	green := color.New(color.FgGreen, color.Bold)

	for _, t := range targets {
		written, err := skills.Install(embeddedFS, t, versionStr)
		if err != nil {
			return fmt.Errorf("failed to install for %s: %w", t.Name, err)
		}

		green.Print("✓ ")
		fmt.Printf("Installed ical-cli skill to %s\n", skills.DisplayPath(skills.SkillDir(t), homeDir))
		fmt.Printf("  Files: %s\n", strings.Join(written, ", "))
	}

	fmt.Println("\nThe skill will be available in your next session.")
	return nil
}

// --- skills uninstall ---

var skillsUninstallCmd = &cobra.Command{
	Use:   "uninstall",
	Short: "Uninstall ical skill from AI agents",
	Long: `Removes the ical agent skill from the selected AI agent's skill directory.

Both --agent codex and --agent others remove ~/.agents/skills/ical-cli/ for
Codex CLI and every other agent that uses this shared copy.
Back up local edits first. --agent codex asks before removing a shared copy.
In scripts, pass --agent others instead of --agent codex to remove it.

ical leaves a separate old copy at ~/.codex/skills/ical-cli/ untouched.
Codex may still load it. To retire it, move it outside all skill directories.`,
	RunE: runSkillsUninstall,
}

func init() {
	skillsUninstallCmd.Flags().StringVar(&skillsAgentFlag, "agent", "", "Agent target: claude, codex, openclaw, others, or all")
	skillsCmd.AddCommand(skillsUninstallCmd)
}

func runSkillsUninstall(cmd *cobra.Command, args []string) error {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("failed to get home directory: %w", err)
	}

	allTargets := skills.DefaultTargets(homeDir)
	targets, err := resolveTargets(allTargets, skillsAgentFlag, homeDir, "uninstall")
	if err != nil {
		return err
	}
	if len(targets) == 0 {
		return nil // user cancelled
	}

	shared, err := checkCodexUpgrade(skillsAgentFlag, targets[0])
	if err != nil {
		return err
	}
	if shared && !confirmSkillAction("Remove "+skills.SkillDir(targets[0])+" for Codex and all other agents that use it?") {
		cmd.Println("Cancelled.")
		return nil
	}

	green := color.New(color.FgGreen, color.Bold)
	yellow := color.New(color.FgYellow)

	for _, t := range targets {
		removed, err := skills.Uninstall(t)
		if err != nil {
			return fmt.Errorf("failed to uninstall from %s: %w", t.Name, err)
		}
		if removed {
			green.Print("✓ ")
			fmt.Printf("Removed ical-cli skill from %s\n", skills.DisplayPath(skills.SkillDir(t), homeDir))
		} else {
			yellow.Print("- ")
			fmt.Printf("Not installed at %s\n", skills.DisplayPath(skills.SkillDir(t), homeDir))
		}
		if t.Key == "codex" {
			legacy := filepath.Join(homeDir, ".codex", "skills", filepath.Base(skills.SkillDir(t)))
			if _, err := os.Stat(legacy); err == nil {
				cmd.Printf("Codex may still load the unmanaged copy at %s. Move only a separate directory, not a link, outside all skill directories.\n", legacy)
			} else if !os.IsNotExist(err) {
				cmd.PrintErrf("Warning: could not check the old Codex skill: %v\n", err)
			}
		}
	}

	return nil
}

// --- skills status ---

var skillsStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show skill installation status",
	RunE:  runSkillsStatus,
}

func init() {
	skillsCmd.AddCommand(skillsStatusCmd)
}

func runSkillsStatus(cmd *cobra.Command, args []string) error {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("failed to get home directory: %w", err)
	}

	allTargets := skills.DefaultTargets(homeDir)
	green := color.New(color.FgGreen)
	red := color.New(color.FgRed)
	yellow := color.New(color.FgYellow)

	fmt.Printf("ical-cli skill (binary %s):\n", versionStr)
	for _, t := range allTargets {
		displayDir := skills.DisplayPath(skills.SkillDir(t), homeDir)
		if !skills.IsInstalled(t) {
			red.Printf("  ✗ ")
			fmt.Printf("%-20s %s (not installed)\n", t.Name, displayDir)
			continue
		}
		installed := skills.InstalledVersion(t)
		if installed == "" {
			yellow.Printf("  ? ")
			fmt.Printf("%-20s %s (installed, unknown version)\n", t.Name, displayDir)
		} else if installed != versionStr {
			yellow.Printf("  ⚠ ")
			fmt.Printf("%-20s %s (installed %s, outdated)\n", t.Name, displayDir, installed)
		} else {
			green.Printf("  ✓ ")
			fmt.Printf("%-20s %s (installed %s)\n", t.Name, displayDir, installed)
		}
	}

	return nil
}

// --- shared helpers ---

// Older scripts used --agent codex to manage a private directory. Require
// confirmation before they can replace or remove an existing shared entry.
// --agent others and --agent all already targeted the shared directory.
func checkCodexUpgrade(flag string, target skills.AgentTarget) (confirm bool, err error) {
	if !strings.EqualFold(strings.TrimSpace(flag), "codex") {
		return false, nil
	}
	shared := skills.SkillDir(target)
	if _, err := os.Lstat(shared); os.IsNotExist(err) {
		return false, nil
	} else if err != nil {
		return false, err
	}
	if !isInteractive() {
		return false, fmt.Errorf("--agent codex now uses %s with other agents. "+
			"Back up local edits and use --agent others to replace or remove this entry", shared)
	}
	return true, nil
}

// resolveTargets determines which agent targets to operate on.
// If --agent is specified, uses that directly.
// Otherwise, shows an interactive huh.MultiSelect picker.
func resolveTargets(allTargets []skills.AgentTarget, agentFlag, homeDir, action string) ([]skills.AgentTarget, error) {
	// If --agent flag provided, resolve directly
	if agentFlag != "" {
		return resolveAgentFlag(allTargets, agentFlag)
	}

	// Check if stdin is a TTY — if not, auto-detect
	if !isInteractive() {
		detected := skills.DetectAgents(allTargets)
		if len(detected) == 0 {
			// Default to claude
			return allTargets[:1], nil
		}
		return detected, nil
	}

	// Interactive multi-select
	return runAgentPicker(allTargets, homeDir, action)
}

func resolveAgentFlag(allTargets []skills.AgentTarget, flag string) ([]skills.AgentTarget, error) {
	flag = strings.ToLower(strings.TrimSpace(flag))
	if flag == "all" {
		return allTargets, nil
	}
	if flag == "others" {
		flag = "codex"
	}
	for _, t := range allTargets {
		if t.Key == flag {
			return []skills.AgentTarget{t}, nil
		}
	}
	return nil, fmt.Errorf("unknown agent %q (valid: claude, codex, openclaw, others, all)", flag)
}

func runAgentPicker(allTargets []skills.AgentTarget, homeDir, action string) ([]skills.AgentTarget, error) {
	detected := skills.DetectAgents(allTargets)
	detectedKeys := make(map[string]bool)
	for _, d := range detected {
		detectedKeys[d.Key] = true
	}

	// Build options
	options := make([]huh.Option[string], len(allTargets))
	for i, t := range allTargets {
		label := fmt.Sprintf("%-20s (%s)", t.Name, skills.DisplayPath(t.BaseDir, homeDir))
		if action == "uninstall" && skills.IsInstalled(t) {
			v := skills.InstalledVersion(t)
			if v != "" {
				label += fmt.Sprintf(" — installed, %s", v)
			} else {
				label += " — installed"
			}
		}
		options[i] = huh.NewOption(label, t.Key)
	}

	// Pre-select based on context
	var preselected []string
	if action == "uninstall" {
		// Pre-check installed agents
		for _, t := range allTargets {
			if skills.IsInstalled(t) {
				preselected = append(preselected, t.Key)
			}
		}
	} else {
		// Pre-check detected agents
		for _, t := range allTargets {
			if detectedKeys[t.Key] {
				preselected = append(preselected, t.Key)
			}
		}
		// If none detected, pre-check all
		if len(preselected) == 0 {
			for _, t := range allTargets {
				preselected = append(preselected, t.Key)
			}
		}
	}

	var selected []string
	title := fmt.Sprintf("%s ical skill for which AI agents?",
		strings.ToUpper(action[:1])+action[1:])

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewMultiSelect[string]().
				Title(title).
				Options(options...).
				Value(&selected).
				Validate(func(s []string) error {
					if len(s) == 0 {
						return fmt.Errorf("select at least one agent")
					}
					return nil
				}),
		),
	).WithTheme(huh.ThemeCatppuccin())

	// Set preselected values
	selected = preselected

	if err := form.Run(); err != nil {
		if err == huh.ErrUserAborted {
			fmt.Println("Cancelled.")
			return nil, nil
		}
		return nil, fmt.Errorf("selection error: %w", err)
	}

	// Map selected keys back to targets
	selectedMap := make(map[string]bool)
	for _, s := range selected {
		selectedMap[s] = true
	}

	var targets []skills.AgentTarget
	for _, t := range allTargets {
		if selectedMap[t.Key] {
			targets = append(targets, t)
		}
	}

	return targets, nil
}

// isInteractive returns true if stdin is a terminal.
func isInteractive() bool {
	return isInteractiveFile(os.Stdin)
}

// isInteractiveFile asks the terminal driver rather than checking for a
// character device: /dev/null is a character device, so "ical skills install
// </dev/null" used to prompt and read EOF as "no".
func isInteractiveFile(f *os.File) bool {
	return term.IsTerminal(f.Fd())
}
