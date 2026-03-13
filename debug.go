package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
)

// debugMode handles the --debug flag to show diagnostic information
func debugMode() {
	ipc, err := NewNiriIPC()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		fmt.Fprintf(os.Stderr, "Make sure NIRI_SOCKET environment variable is set\n")
		os.Exit(1)
	}

	fmt.Println("Nirimon Debug Mode")
	fmt.Println("==================")
	fmt.Println()

	fmt.Printf("NIRI_SOCKET: %s\n", os.Getenv("NIRI_SOCKET"))
	fmt.Println()

	err = ipc.Connect()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error connecting to Niri IPC: %v\n", err)
		os.Exit(1)
	}
	defer ipc.Close()

	fmt.Println("Connected to Niri IPC socket ✓")
	fmt.Println()

	fmt.Println("Fetching outputs...")
	outputs, err := ipc.GetOutputs()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting outputs: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Found %d output(s):\n\n", len(outputs))

	for i, output := range outputs {
		fmt.Printf("[%d] %s\n", i+1, output.Name)
		fmt.Printf("    Make/Model: %s %s\n", output.Make, output.Model)
		fmt.Printf("    Serial: %s\n", output.Serial)
		fmt.Printf("    Position: (%d, %d)\n", output.X, output.Y)
		fmt.Printf("    Scale: %.2f\n", output.Scale)
		fmt.Printf("    Active: %v\n", output.Active)
		fmt.Printf("    Current Mode: %d\n", output.Current)
		fmt.Printf("    Available Modes: %d\n", len(output.Modes))

		if output.Active && output.Current >= 0 && output.Current < len(output.Modes) {
			mode := output.Modes[output.Current]
			fmt.Printf("    Current Resolution: %dx%d@%.1fHz\n",
				mode.Width, mode.Height, float32(mode.RefreshRate)/1000)
		}

		fmt.Printf("    VRR: %v (supported: %v)\n", output.VRREnabled, output.VRRSupported)
		fmt.Printf("    Transform: %s\n", output.Transform.String())
		fmt.Println()
	}

	fmt.Println("Current Layout (JSON):")
	fmt.Println("=====================")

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

	data, _ := json.MarshalIndent(layout, "", "  ")
	fmt.Println(string(data))
}

func init() {
	flag.BoolFunc("debug", "Show debug information and system status", func(s string) error {
		debugMode()
		os.Exit(0)
		return nil
	})
}
