package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// OutputConfig represents an output section in the KDL config
type NiriOutputConfig struct {
	Name        string
	Off         bool
	Mode        string // e.g., "1920x1080@120.030"
	Scale       float64
	Transform   string // e.g., "normal", "90", "270", etc.
	PositionX   int
	PositionY   int
	HasPosition bool // true means position should be explicitly written/applied
}

// KDLManager handles reading and writing Niri KDL config files
type KDLManager struct {
	ConfigDir string // ~/.config/niri
}

// NewKDLManager creates a new KDLManager
func NewKDLManager(configDir string) *KDLManager {
	return &KDLManager{ConfigDir: configDir}
}

// BackupConfig copies the output config file to destPath.
// Returns the source config path so callers know what was backed up.
func (m *KDLManager) BackupConfig(destPath string) (string, error) {
	srcPath, err := m.FindOutputsConfigFile()
	if err != nil {
		return "", fmt.Errorf("cannot find config to backup: %w", err)
	}

	data, err := os.ReadFile(srcPath)
	if err != nil {
		return srcPath, fmt.Errorf("failed to read config for backup: %w", err)
	}

	// Ensure destination directory exists
	if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
		return srcPath, fmt.Errorf("failed to create backup directory: %w", err)
	}

	if err := os.WriteFile(destPath, data, 0644); err != nil {
		return srcPath, fmt.Errorf("failed to write backup: %w", err)
	}

	return srcPath, nil
}

// RestoreConfig replaces the config file at configFilePath with the backup at backupPath.
func (m *KDLManager) RestoreConfig(backupPath, configFilePath string) error {
	data, err := os.ReadFile(backupPath)
	if err != nil {
		return fmt.Errorf("failed to read backup: %w", err)
	}

	if err := os.WriteFile(configFilePath, data, 0644); err != nil {
		return fmt.Errorf("failed to restore config: %w", err)
	}

	return nil
}

// FindOutputsConfigFile finds where outputs are configured in KDL files
// Returns the path to the file containing output definitions
func (m *KDLManager) FindOutputsConfigFile() (string, error) {
	mainConfig := filepath.Join(m.ConfigDir, "config.kdl")

	// First, check if main config exists
	if _, err := os.Stat(mainConfig); err != nil {
		return "", fmt.Errorf("niri config not found at %s", mainConfig)
	}

	// Read main config to check for output definitions and imports
	content, err := os.ReadFile(mainConfig)
	if err != nil {
		return "", err
	}

	contentStr := string(content)

	// Check if outputs are defined in main config
	if strings.Contains(contentStr, `output "`) {
		return mainConfig, nil
	}

	// Look for imports/includes that might contain outputs (especially cfg/display.kdl)
	importPattern := regexp.MustCompile(`(?:import|include)\s+"([^"]+)"`)
	matches := importPattern.FindAllStringSubmatch(contentStr, -1)

	// Check common display config locations
	possibleLocations := []string{
		filepath.Join(m.ConfigDir, "cfg", "displays.kdl"),
		filepath.Join(m.ConfigDir, "displays.kdl"),
	}

	// Also check imports found in config
	for _, match := range matches {
		if len(match) > 1 {
			importPath := match[1]
			// Handle relative paths
			if !filepath.IsAbs(importPath) {
				importPath = filepath.Join(m.ConfigDir, importPath)
			}
			possibleLocations = append(possibleLocations, importPath)
		}
	}

	// Check each possible location
	for _, loc := range possibleLocations {
		if content, err := os.ReadFile(loc); err == nil {
			if strings.Contains(string(content), `output "`) {
				return loc, nil
			}
		}
	}

	// If no outputs found anywhere, return main config path
	// (new outputs will be added there)
	return mainConfig, nil
}

// ReadOutputs reads all output configurations from the config file
func (m *KDLManager) ReadOutputs() (map[string]*NiriOutputConfig, error) {
	configFile, err := m.FindOutputsConfigFile()
	if err != nil {
		return nil, err
	}

	content, err := os.ReadFile(configFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	return parseOutputsFromKDL(string(content))
}

// WriteOutput writes/updates a single output configuration to the KDL file only.
// Call ApplyOutputTemporarily separately if you want the change live in the current session.
func (m *KDLManager) WriteOutput(output *NiriOutputConfig) error {
	configFile, err := m.FindOutputsConfigFile()
	if err != nil {
		return err
	}

	content, err := os.ReadFile(configFile)
	if err != nil {
		return fmt.Errorf("failed to read config file: %w", err)
	}

	contentStr := string(content)
	newContent := updateOutputInKDL(contentStr, output)

	err = os.WriteFile(configFile, []byte(newContent), 0644)
	if err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

// ApplyOutputTemporarily applies an output configuration temporarily via niri msg.
// Niri treats these as session-only changes; they are not saved to the config file.
// Separate niri msg invocations are required for each property.
func ApplyOutputTemporarily(output *NiriOutputConfig) error {
	name := output.Name

	if output.Off {
		return runNiriMsg("msg", "output", name, "off")
	}

	// Turn the output on first (no-op if already on)
	if err := runNiriMsg("msg", "output", name, "on"); err != nil {
		// Ignore "on" errors — the output may already be on
		_ = err
	}

	if output.Mode != "" {
		if err := runNiriMsg("msg", "output", name, "mode", output.Mode); err != nil {
			return fmt.Errorf("set mode: %w", err)
		}
	}

	if output.Scale > 0 {
		if err := runNiriMsg("msg", "output", name, "scale", fmt.Sprintf("%g", output.Scale)); err != nil {
			return fmt.Errorf("set scale: %w", err)
		}
	}

	if output.Transform != "" && output.Transform != "normal" {
		if err := runNiriMsg("msg", "output", name, "transform", output.Transform); err != nil {
			return fmt.Errorf("set transform: %w", err)
		}
	}

	if output.HasPosition {
		if err := runNiriMsg("msg", "output", name, "position", "set",
			fmt.Sprintf("%d", output.PositionX),
			fmt.Sprintf("%d", output.PositionY)); err != nil {
			return fmt.Errorf("set position: %w", err)
		}
	}

	return nil
}

// runNiriMsg executes a niri CLI command and returns any error with stderr included.
func runNiriMsg(args ...string) error {
	cmd := exec.Command("niri", args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("niri %s failed: %w (output: %s)",
			strings.Join(args[1:], " "), err, strings.TrimSpace(string(out)))
	}
	return nil
}

// parseOutputsFromKDL parses output configurations from KDL content
func parseOutputsFromKDL(content string) (map[string]*NiriOutputConfig, error) {
	outputs := make(map[string]*NiriOutputConfig)

	// Regular expressions to match output blocks and their properties
	outputPattern := regexp.MustCompile(`output\s+"([^"]+)"\s*\{([^}]*)\}`)
	outputMatches := outputPattern.FindAllStringSubmatch(content, -1)

	for _, match := range outputMatches {
		if len(match) < 3 {
			continue
		}

		name := match[1]
		blockContent := match[2]

		config := &NiriOutputConfig{Name: name}

		// Check for "off" flag
		if regexp.MustCompile(`^\s*off\s*$|^\s*off\s+|^\s*//.*off`).MatchString(blockContent) {
			config.Off = true
		}

		// Parse mode
		modePattern := regexp.MustCompile(`mode\s+"([^"]+)"`)
		if modeMatch := modePattern.FindStringSubmatch(blockContent); len(modeMatch) > 1 {
			config.Mode = modeMatch[1]
		}

		// Parse scale
		scalePattern := regexp.MustCompile(`scale\s+([\d.]+)`)
		if scaleMatch := scalePattern.FindStringSubmatch(blockContent); len(scaleMatch) > 1 {
			if scale, err := strconv.ParseFloat(scaleMatch[1], 64); err == nil {
				config.Scale = scale
			}
		}

		// Parse transform
		transformPattern := regexp.MustCompile(`transform\s+"([^"]+)"`)
		if transformMatch := transformPattern.FindStringSubmatch(blockContent); len(transformMatch) > 1 {
			config.Transform = transformMatch[1]
		}

		// Parse position
		posPattern := regexp.MustCompile(`position\s+x=(-?\d+)\s+y=(-?\d+)`)
		if posMatch := posPattern.FindStringSubmatch(blockContent); len(posMatch) > 2 {
			if x, err := strconv.Atoi(posMatch[1]); err == nil {
				config.PositionX = x
			}
			if y, err := strconv.Atoi(posMatch[2]); err == nil {
				config.PositionY = y
			}
		}

		outputs[name] = config
	}

	return outputs, nil
}

// updateOutputInKDL updates or adds an output configuration in KDL content
func updateOutputInKDL(content string, output *NiriOutputConfig) string {
	// Build the new output block
	var block strings.Builder
	block.WriteString(fmt.Sprintf(`output "%s" {`, output.Name))

	if output.Off {
		block.WriteString("\n    off")
	} else {
		if output.Mode != "" {
			block.WriteString(fmt.Sprintf("\n    mode \"%s\"", output.Mode))
		}
		if output.Scale > 0 {
			block.WriteString(fmt.Sprintf("\n    scale %g", output.Scale))
		}
		if output.Transform != "" && output.Transform != "normal" {
			block.WriteString(fmt.Sprintf("\n    transform \"%s\"", output.Transform))
		}
		if output.HasPosition {
			block.WriteString(fmt.Sprintf("\n    position x=%d y=%d", output.PositionX, output.PositionY))
		} else if output.PositionX != 0 || output.PositionY != 0 {
			block.WriteString(fmt.Sprintf("\n    position x=%d y=%d", output.PositionX, output.PositionY))
		}
	}

	block.WriteString("\n}")

	// Check if output already exists
	outputPattern := regexp.MustCompile(fmt.Sprintf(`output "%s"\s*\{[^}]*\}`, regexp.QuoteMeta(output.Name)))

	if outputPattern.MatchString(content) {
		// Replace existing output
		return outputPattern.ReplaceAllString(content, block.String())
	}

	// Add new output before includes/imports (or at end if no includes/imports)
	importPattern := regexp.MustCompile(`\n(?:import|include)\s+"`)
	if importPattern.MatchString(content) {
		// Find the first import/include and add output before it
		return importPattern.ReplaceAllString(content, "\n"+block.String()+"\n\ninclude \"")
	}

	// Add at the end
	return content + "\n\n" + block.String()
}
