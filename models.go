package main

// Mode represents an available display mode (resolution and refresh rate)
type Mode struct {
	Width       uint16
	Height      uint16
	RefreshRate uint32 // In millihertz (e.g., 60000 for 60Hz)
	IsPreferred bool
}

// Transform represents monitor rotation/transformation
type Transform int

const (
	TransformNormal Transform = iota
	Transform90
	Transform180
	Transform270
	TransformFlipped
	TransformFlipped90
	TransformFlipped180
	TransformFlipped270
)

func (t Transform) String() string {
	names := []string{
		"Normal", "90°", "180°", "270°",
		"Flipped", "Flipped 90°", "Flipped 180°", "Flipped 270°",
	}
	if t >= 0 && t < Transform(len(names)) {
		return names[t]
	}
	return "Unknown"
}

// Output represents a connected monitor
type Output struct {
	Name         string
	Make         string
	Model        string
	Serial       string
	Modes        []Mode
	Current      int // Index of current mode, -1 if off
	X            int32
	Y            int32
	Scale        float64
	Transform    Transform
	VRRSupported bool
	VRREnabled   bool
	Active       bool // Whether output is enabled
}

// Layout represents the current arrangement of all monitors
type Layout struct {
	Outputs map[string]OutputConfig `json:"outputs"`
}

// OutputConfig holds the configuration for a single output
type OutputConfig struct {
	X          int32      `json:"x"`
	Y          int32      `json:"y"`
	Scale      float64    `json:"scale"`
	Transform  int        `json:"transform"`
	Mode       ModeConfig `json:"mode,omitempty"`
	VRREnabled bool       `json:"vrr_enabled"`
	Active     bool       `json:"active"`
}

// ModeConfig holds resolution and refresh rate
type ModeConfig struct {
	Width       uint16 `json:"width"`
	Height      uint16 `json:"height"`
	RefreshRate uint32 `json:"refresh_rate"`
}

// Profile holds a saved monitor layout configuration
type Profile struct {
	Name      string                  `json:"name"`
	Timestamp int64                   `json:"timestamp"`
	Outputs   map[string]OutputConfig `json:"outputs"`
}

// UIState holds the current state of the UI
type UIState struct {
	SelectedOutput    int
	GridSize          int
	SnapMode          SnapMode
	Outputs           []Output
	LastAppliedLayout Layout
	UndoStack         []Layout
}

// SnapMode represents different snapping behaviors
type SnapMode int

const (
	SnapNone SnapMode = iota
	SnapEdges
	SnapCenters
	SnapGrid
)

func (s SnapMode) String() string {
	names := []string{"None", "Edges", "Centers", "Grid"}
	if s >= 0 && s < SnapMode(len(names)) {
		return names[s]
	}
	return "Unknown"
}
