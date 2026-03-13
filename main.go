package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
)

const version = "0.4.0"

func main() {
	// Parse command line flags
	showVersion := flag.Bool("version", false, "Show version")
	profileName := flag.String("profile", "", "Apply a saved profile and exit")
	listProfiles := flag.Bool("list-profiles", false, "List available profiles in JSON format")
	activeProfile := flag.Bool("active-profile", false, "Show currently active profile")
	configDir := flag.String("config-dir", "", "Custom config directory")
	flag.Parse()

	// Initialize configuration
	config, err := NewConfig()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: Failed to initialize config: %v\n", err)
		os.Exit(1)
	}

	if *configDir != "" {
		config.ConfigDir = *configDir
		config.ProfilesDir = *configDir + "/profiles"
	}

	// Initialize Niri IPC
	ipc, err := NewNiriIPC()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		fmt.Fprintf(os.Stderr, "Make sure you're running this under Niri and the NIRI_SOCKET is set.\n")
		os.Exit(1)
	}

	err = ipc.Connect()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: Failed to connect to Niri: %v\n", err)
		os.Exit(1)
	}
	defer ipc.Close()

	// Initialize KDL config manager
	niriConfigDir := os.Getenv("HOME") + "/.config/niri"
	kdlManager := NewKDLManager(niriConfigDir)

	// Handle version flag
	if *showVersion {
		fmt.Printf("nirimon v%s\n", version)
		os.Exit(0)
	}

	// Handle list-profiles flag
	if *listProfiles {
		profiles, err := config.ListProfiles()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		data, err := json.MarshalIndent(profiles, "", "  ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		fmt.Println(string(data))
		os.Exit(0)
	}

	// Handle active-profile flag
	if *activeProfile {
		outputs, err := ipc.GetOutputs()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: Failed to get outputs: %v\n", err)
			os.Exit(1)
		}

		layout := Layout{
			Outputs: make(map[string]OutputConfig),
		}

		for _, output := range outputs {
			cfg := OutputConfig{
				X:          output.X,
				Y:          output.Y,
				Scale:      output.Scale,
				Transform:  int(output.Transform),
				VRREnabled: output.VRREnabled,
				Active:     output.Active,
			}

			if output.Current >= 0 && output.Current < len(output.Modes) {
				mode := output.Modes[output.Current]
				cfg.Mode = ModeConfig{
					Width:       mode.Width,
					Height:      mode.Height,
					RefreshRate: mode.RefreshRate,
				}
			}

			layout.Outputs[output.Name] = cfg
		}

		data, err := json.MarshalIndent(layout, "", "  ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		fmt.Println(string(data))
		os.Exit(0)
	}

	// Handle apply-profile flag
	if *profileName != "" {
		outputs, err := ipc.GetOutputs()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: Failed to get outputs: %v\n", err)
			os.Exit(1)
		}

		pm := NewProfileManager(config, kdlManager)
		err = pm.ApplyProfile(*profileName, outputs)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: Failed to apply profile: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Applied profile: %s\n", *profileName)
		os.Exit(0)
	}

	// Otherwise, show help or launch TUI
	if len(os.Args) > 1 && os.Args[1] == "profiles" {
		// Show interactive profile menu
		showProfileMenu(config, ipc)
		os.Exit(0)
	}

	if len(os.Args) > 1 && os.Args[1] == "help" {
		showHelp()
		os.Exit(0)
	}

	// Launch interactive TUI
	launchTUI(config, ipc, kdlManager)
}

func showHelp() {
	fmt.Printf(`nirimon v%s - Niri Monitor Manager

USAGE:
  nirimon                         Launch interactive TUI
  nirimon --version              Show version
  nirimon --profile <name>       Apply a saved profile
  nirimon profiles               Show profile selection menu
  nirimon --list-profiles        List profiles in JSON format
  nirimon --active-profile       Show current monitor layout
  nirimon --config-dir <dir>     Use custom config directory
  nirimon --debug                Show debug info and monitor status
  nirimon help                   Show this help

KEYBOARD SHORTCUTS (in TUI):
  Navigation:
    Tab/Shift+Tab               Cycle between outputs
    ↑↓←→ Arrow Keys or hjkl     Move output by 1 grid unit
    Shift+Arrow/Shift+hjkl      Move output by 10 grid units
  
  Configuration:
    R                           Change resolution/refresh rate
    S                           Adjust scale/DPI
    T                           Change rotation/transform
    V                           Toggle VRR (Variable Refresh Rate)
    Space                       Enable/disable output
    G                           Change grid size
    L                           Change snap mode (None/Edges/Centers/Grid)
    M                           Open mode picker
  
  Profiles:
    P                           Save current layout as profile
    O                           Load and apply a profile
    D                           Delete a profile
  
  Other:
    A                           Apply all changes to Niri
    F5                          Refresh output status
    Z                           Undo last change
    Q or Ctrl+C                 Quit

EXAMPLES:
  # Start interactive mode
  nirimon

  # Apply a profile named "home"
  nirimon --profile home

  # List all available profiles
  nirimon --list-profiles

  # See current monitor layout
  nirimon --active-profile

CONFIGURATION:
  Config files are stored in: ~/.config/nirimon/
  Profiles are stored in:     ~/.config/nirimon/profiles/

For more information and bug reports, visit:
  https://github.com/rickycbanks/nirimon
`, version)
}

func showProfileMenu(config *Config, ipc *NiriIPC) {
	profiles, err := config.ListProfiles()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: Failed to list profiles: %v\n", err)
		os.Exit(1)
	}

	if len(profiles) == 0 {
		fmt.Println("No profiles saved yet.")
		fmt.Println("Use 'nirimon' in interactive mode and press P to save a profile.")
		os.Exit(0)
	}

	fmt.Println("Available profiles:")
	for i, name := range profiles {
		fmt.Printf("  %d. %s\n", i+1, name)
	}

	// TODO: Interactive selection - for now just list
	fmt.Println("\nUse 'nirimon --profile <name>' to apply a profile")
}

func launchTUI(config *Config, ipc *NiriIPC, kdlManager *KDLManager) {
	// Get outputs
	outputs, err := ipc.GetOutputs()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: Failed to get outputs: %v\n", err)
		os.Exit(1)
	}

	if len(outputs) == 0 {
		fmt.Println("No outputs detected!")
		os.Exit(1)
	}

	// Backup the current KDL config so we can restore it if the session ends
	// without an explicit save.
	backupPath := filepath.Join(config.ConfigDir, "backup.kdl")
	backupConfigPath, backupErr := kdlManager.BackupConfig(backupPath)
	if backupErr != nil {
		fmt.Fprintf(os.Stderr, "Warning: could not backup Niri config: %v\n", backupErr)
		backupPath = ""
		backupConfigPath = ""
	}

	// Create update state and profile manager
	updateState := NewUpdateState(outputs, ipc)
	profileManager := NewProfileManager(config, kdlManager)

	// Create and run the TUI
	model := NewModel(config, ipc, updateState, profileManager, backupPath, backupConfigPath)
	p := tea.NewProgram(model, tea.WithAltScreen())

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running TUI: %v\n", err)
		os.Exit(1)
	}
}
