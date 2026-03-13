package main

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
)

// NiriIPC handles communication with Niri via its IPC socket
type NiriIPC struct {
	socket string
	conn   net.Conn
}

// NewNiriIPC creates a new IPC connection
func NewNiriIPC() (*NiriIPC, error) {
	socket := os.Getenv("NIRI_SOCKET")
	if socket == "" {
		return nil, fmt.Errorf("NIRI_SOCKET environment variable not set")
	}

	return &NiriIPC{socket: socket}, nil
}

// Connect establishes a connection to the Niri socket
func (n *NiriIPC) Connect() error {
	conn, err := net.Dial("unix", n.socket)
	if err != nil {
		return fmt.Errorf("failed to connect to Niri socket: %w", err)
	}
	n.conn = conn
	return nil
}

// Close closes the connection
func (n *NiriIPC) Close() error {
	if n.conn != nil {
		return n.conn.Close()
	}
	return nil
}

// GetOutputs retrieves all connected outputs/monitors
func (n *NiriIPC) GetOutputs() ([]Output, error) {
	if n.conn == nil {
		return nil, fmt.Errorf("not connected to Niri IPC")
	}

	req := map[string]interface{}{"Outputs": nil}
	reqBytes, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	_, err = n.conn.Write(append(reqBytes, '\n'))
	if err != nil {
		return nil, fmt.Errorf("failed to write to socket: %w", err)
	}

	// Parse response
	decoder := json.NewDecoder(n.conn)
	var resp struct {
		Ok struct {
			Outputs map[string]NiriOutput `json:"Outputs"`
		} `json:"Ok"`
		Err string `json:"Err"`
	}

	err = decoder.Decode(&resp)
	if err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if resp.Err != "" {
		return nil, fmt.Errorf("Niri IPC error: %s", resp.Err)
	}

	// Convert NiriOutput map to Output slice
	var outputs []Output
	for name, no := range resp.Ok.Outputs {
		// Ensure the output name is set
		if no.Name == "" {
			no.Name = name
		}
		output := convertNiriOutput(no)
		outputs = append(outputs, output)
	}

	return outputs, nil
}

// NOTE: Output configuration (scale, mode, transform, position) in Niri is done via
// KDL config file (~/.config/niri/config.kdl), not IPC. The NiriIPC provides read-only
// access to output information. Use KDLManager to modify output settings and then call
// ReloadNiriConfig() to apply changes.

// NiriOutput represents the raw Niri output structure
type NiriOutput struct {
	Name    string     `json:"name"`
	Make    string     `json:"make"`
	Model   string     `json:"model"`
	Serial  string     `json:"serial"`
	Modes   []NiriMode `json:"modes"`
	Current *int       `json:"current_mode"` // null if off
	Logical *struct {
		X         int32   `json:"x"`
		Y         int32   `json:"y"`
		Width     uint32  `json:"width"`
		Height    uint32  `json:"height"`
		Scale     float64 `json:"scale"`
		Transform string  `json:"transform"`
	} `json:"logical"`
	VRRSupported bool `json:"vrr_supported"`
	VRREnabled   bool `json:"vrr_enabled"`
}

// NiriMode represents a display mode from Niri
type NiriMode struct {
	Width       uint16 `json:"width"`
	Height      uint16 `json:"height"`
	RefreshRate uint32 `json:"refresh_rate"`
	IsPreferred bool   `json:"is_preferred"`
}

// convertNiriOutput converts a NiriOutput to an Output
func convertNiriOutput(no NiriOutput) Output {
	out := Output{
		Name:         no.Name,
		Make:         no.Make,
		Model:        no.Model,
		Serial:       no.Serial,
		Modes:        []Mode{},
		Current:      -1,
		X:            0,
		Y:            0,
		Scale:        1.0,
		Transform:    TransformNormal,
		VRRSupported: no.VRRSupported,
		VRREnabled:   no.VRREnabled,
		Active:       no.Current != nil,
	}

	if no.Current != nil {
		out.Current = *no.Current
	}

	for _, nm := range no.Modes {
		out.Modes = append(out.Modes, Mode{
			Width:       nm.Width,
			Height:      nm.Height,
			RefreshRate: nm.RefreshRate,
			IsPreferred: nm.IsPreferred,
		})
	}

	if no.Logical != nil {
		out.X = no.Logical.X
		out.Y = no.Logical.Y
		out.Scale = no.Logical.Scale
		out.Transform = parseTransform(no.Logical.Transform)
	}

	return out
}

// parseTransform converts Niri transform string to Transform enum
func parseTransform(t string) Transform {
	switch t {
	case "Normal":
		return TransformNormal
	case "90":
		return Transform90
	case "180":
		return Transform180
	case "270":
		return Transform270
	case "Flipped":
		return TransformFlipped
	case "Flipped90":
		return TransformFlipped90
	case "Flipped180":
		return TransformFlipped180
	case "Flipped270":
		return TransformFlipped270
	default:
		return TransformNormal
	}
}
