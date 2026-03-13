package main

import (
	"fmt"
)

// ProfileManager handles saving and applying monitor layout profiles
type ProfileManager struct {
	config      *Config
	kdlManager  *KDLManager
}

// NewProfileManager creates a new profile manager
func NewProfileManager(config *Config, kdlManager *KDLManager) *ProfileManager {
	return &ProfileManager{
		config:     config,
		kdlManager: kdlManager,
	}
}

// SaveCurrentLayout saves the current output configuration as a profile
func (pm *ProfileManager) SaveCurrentLayout(name string, outputs []Output) error {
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

	return pm.config.SaveProfile(name, layout)
}

// ApplyProfile applies a saved profile to the outputs
func (pm *ProfileManager) ApplyProfile(name string, outputs []Output) error {
	profile, err := pm.config.LoadProfile(name)
	if err != nil {
		return fmt.Errorf("failed to load profile: %w", err)
	}

	// Apply each output configuration
	for outputName, cfg := range profile.Outputs {
		// Check if output exists
		var found bool
		for _, output := range outputs {
			if output.Name == outputName {
				found = true
				break
			}
		}

		if !found {
			// Output no longer exists, skip
			continue
		}

		// Build the KDL config for this output
		kdlCfg := &NiriOutputConfig{
			Name:      outputName,
			Off:       !cfg.Active,
			Scale:     cfg.Scale,
		}

		// Transform from integer representation to string
		if cfg.Transform < len([]Transform{
			TransformNormal, Transform90, Transform180, Transform270,
			TransformFlipped, TransformFlipped90, TransformFlipped180, TransformFlipped270,
		}) {
			kdlCfg.Transform = transformToString(Transform(cfg.Transform))
		}

		// Set position
		kdlCfg.PositionX = int(cfg.X)
		kdlCfg.PositionY = int(cfg.Y)

		// Set mode if specified
		if cfg.Mode.Width > 0 && cfg.Mode.Height > 0 {
			kdlCfg.Mode = formatModeString(cfg.Mode.Width, cfg.Mode.Height, cfg.Mode.RefreshRate)
		}

		// Write to KDL config
		err := pm.kdlManager.WriteOutput(kdlCfg)
		if err != nil {
			return fmt.Errorf("failed to write output config for %s: %w", outputName, err)
		}
	}

	return nil
}

// GetProfilesList returns a list of available profiles
func (pm *ProfileManager) GetProfilesList() ([]string, error) {
	return pm.config.ListProfiles()
}

// DeleteProfile removes a profile
func (pm *ProfileManager) DeleteProfile(name string) error {
	return pm.config.DeleteProfile(name)
}

// ProfileExists checks if a profile exists
func (pm *ProfileManager) ProfileExists(name string) bool {
	return pm.config.ProfileExists(name)
}
