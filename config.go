package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Config holds application configuration and preferences
type Config struct {
	ConfigDir       string
	ProfilesDir     string
	DefaultGridSize int
	DefaultSnapMode SnapMode
}

// NewConfig creates a new config instance with defaults
func NewConfig() (*Config, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get home directory: %w", err)
	}

	configDir := filepath.Join(homeDir, ".config", "nirimon")
	profilesDir := filepath.Join(configDir, "profiles")

	// Create directories if they don't exist
	err = os.MkdirAll(profilesDir, 0755)
	if err != nil {
		return nil, fmt.Errorf("failed to create config directory: %w", err)
	}

	cfg := &Config{
		ConfigDir:       configDir,
		ProfilesDir:     profilesDir,
		DefaultGridSize: 8,
		DefaultSnapMode: SnapNone,
	}

	return cfg, nil
}

// SaveProfile saves a layout as a named profile
func (c *Config) SaveProfile(name string, layout Layout) error {
	profile := Profile{
		Name:      name,
		Timestamp: time.Now().Unix(),
		Outputs:   layout.Outputs,
	}

	profilePath := filepath.Join(c.ProfilesDir, name+".json")

	data, err := json.MarshalIndent(profile, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal profile: %w", err)
	}

	err = os.WriteFile(profilePath, data, 0644)
	if err != nil {
		return fmt.Errorf("failed to write profile: %w", err)
	}

	return nil
}

// LoadProfile loads a named profile
func (c *Config) LoadProfile(name string) (*Profile, error) {
	profilePath := filepath.Join(c.ProfilesDir, name+".json")

	data, err := os.ReadFile(profilePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read profile: %w", err)
	}

	var profile Profile
	err = json.Unmarshal(data, &profile)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal profile: %w", err)
	}

	return &profile, nil
}

// ListProfiles returns a list of all available profiles
func (c *Config) ListProfiles() ([]string, error) {
	entries, err := os.ReadDir(c.ProfilesDir)
	if err != nil {
		return nil, fmt.Errorf("failed to list profiles: %w", err)
	}

	var profiles []string
	for _, entry := range entries {
		if !entry.IsDir() && filepath.Ext(entry.Name()) == ".json" {
			// Remove .json extension
			name := entry.Name()[:len(entry.Name())-5]
			profiles = append(profiles, name)
		}
	}

	return profiles, nil
}

// DeleteProfile removes a profile
func (c *Config) DeleteProfile(name string) error {
	profilePath := filepath.Join(c.ProfilesDir, name+".json")
	err := os.Remove(profilePath)
	if err != nil {
		return fmt.Errorf("failed to delete profile: %w", err)
	}
	return nil
}

// ProfileExists checks if a profile exists
func (c *Config) ProfileExists(name string) bool {
	profilePath := filepath.Join(c.ProfilesDir, name+".json")
	_, err := os.Stat(profilePath)
	return err == nil
}
