package main

import (
	"fmt"
	"os"
	"path/filepath"
)

// formatModeString formats a mode into the KDL format: "WIDTHxHEIGHT@REFRESH"
func formatModeString(width uint16, height uint16, refreshRate uint32) string {
	if refreshRate == 0 {
		return fmt.Sprintf("%dx%d", width, height)
	}
	// refreshRate is in millihertz, convert to Hz with 3 decimal places
	refreshHz := float64(refreshRate) / 1000.0
	return fmt.Sprintf("%dx%d@%.3f", width, height, refreshHz)
}

// transformToString converts Transform enum to KDL string representation
func transformToString(transform Transform) string {
	transforms := map[Transform]string{
		TransformNormal:       "normal",
		Transform90:           "90",
		Transform180:          "180",
		Transform270:          "270",
		TransformFlipped:      "flipped",
		TransformFlipped90:    "flipped-90",
		TransformFlipped180:   "flipped-180",
		TransformFlipped270:   "flipped-270",
	}
	if str, ok := transforms[transform]; ok {
		return str
	}
	return "normal"
}

// UpdateState represents operations for updating monitor positions and configurations
type UpdateState struct {
	outputs      []Output         // Current display state (in-memory / staged)
	original     []Output         // Original state at startup (for revert)
	ipc          *NiriIPC
	kdlManager   *KDLManager
	hasPending   bool             // Whether there are staged-but-unapplied changes
	lastMoveTime map[string]int64 // Track last move time per output (for debouncing)
}

// NewUpdateState creates a new update state manager
func NewUpdateState(outputs []Output, ipc *NiriIPC) *UpdateState {
	configDir := filepath.Join(os.Getenv("HOME"), ".config", "niri")
	kdlMgr := NewKDLManager(configDir)
	// Deep copy outputs for original state
	originalCopy := make([]Output, len(outputs))
	copy(originalCopy, outputs)
	return &UpdateState{
		outputs:      outputs,
		original:     originalCopy,
		ipc:          ipc,
		kdlManager:   kdlMgr,
		hasPending:   false,
		lastMoveTime: make(map[string]int64),
	}
}

// HasPendingChanges returns true if there are unapplied changes
func (us *UpdateState) HasPendingChanges() bool {
	return us.hasPending
}

// MarkPending marks that there are pending changes
func (us *UpdateState) MarkPending() {
	us.hasPending = true
}

// MoveOutput moves an output by dx, dy grid units with optional snapping.
// In SnapGrid mode dx/dy are rounded up to the nearest grid step so the
// position always advances by at least one full grid unit (avoids snapping back).
// Changes are applied in-memory only until ApplyAllChanges() is called.
func (us *UpdateState) MoveOutput(outputIdx int, dx, dy int32, gridSize int, snapMode SnapMode) error {
	if outputIdx < 0 || outputIdx >= len(us.outputs) {
		return fmt.Errorf("invalid output index: %d", outputIdx)
	}

	output := &us.outputs[outputIdx]

	// In grid-snap mode guarantee the step is at least one full grid unit,
	// otherwise a 1-px delta snaps straight back to the original position.
	if snapMode == SnapGrid && gridSize > 1 {
		gs := int32(gridSize)
		if dx > 0 && dx < gs {
			dx = gs
		} else if dx < 0 && dx > -gs {
			dx = -gs
		}
		if dy > 0 && dy < gs {
			dy = gs
		} else if dy < 0 && dy > -gs {
			dy = -gs
		}
	}

	newX := output.X + dx
	newY := output.Y + dy

	// Apply snapping if enabled
	if snapMode != SnapNone {
		newX, newY = us.applySnapping(outputIdx, newX, newY, gridSize, snapMode)
	}

	// Update only in-memory state — DO NOT write to config or apply yet
	output.X = newX
	output.Y = newY
	us.MarkPending()
	return nil
}

// SetScale sets the scale factor for an output
// Changes are applied in-memory only until ApplyAllChanges() is called
func (us *UpdateState) SetScale(outputIdx int, scale float64) error {
	if outputIdx < 0 || outputIdx >= len(us.outputs) {
		return fmt.Errorf("invalid output index: %d", outputIdx)
	}

	if scale < 0.5 || scale > 3.0 {
		return fmt.Errorf("scale must be between 0.5 and 3.0, got %.2f", scale)
	}

	output := &us.outputs[outputIdx]
	output.Scale = scale
	us.MarkPending()
	return nil
}

// AdjustScale adjusts the scale by a delta (e.g., +0.05 or -0.05)
func (us *UpdateState) AdjustScale(outputIdx int, delta float64) error {
	if outputIdx < 0 || outputIdx >= len(us.outputs) {
		return fmt.Errorf("invalid output index: %d", outputIdx)
	}

	output := &us.outputs[outputIdx]
	newScale := output.Scale + delta

	return us.SetScale(outputIdx, newScale)
}

// SetMode sets the resolution and refresh rate for an output
// Changes are applied in-memory only until ApplyAllChanges() is called
func (us *UpdateState) SetMode(outputIdx int, modeIdx int) error {
	if outputIdx < 0 || outputIdx >= len(us.outputs) {
		return fmt.Errorf("invalid output index: %d", outputIdx)
	}

	output := &us.outputs[outputIdx]
	if modeIdx < 0 || modeIdx >= len(output.Modes) {
		return fmt.Errorf("invalid mode index: %d", modeIdx)
	}

	output.Current = modeIdx
	us.MarkPending()
	return nil
}

// SetTransform sets the rotation/transformation for an output
// Changes are applied in-memory only until ApplyAllChanges() is called
func (us *UpdateState) SetTransform(outputIdx int, transform Transform) error {
	if outputIdx < 0 || outputIdx >= len(us.outputs) {
		return fmt.Errorf("invalid output index: %d", outputIdx)
	}

	output := &us.outputs[outputIdx]
	output.Transform = transform
	us.MarkPending()
	return nil
}

// ToggleActive toggles whether an output is enabled/disabled.
// Change is staged in-memory only; call ApplyAllChanges() to persist.
func (us *UpdateState) ToggleActive(outputIdx int) error {
	if outputIdx < 0 || outputIdx >= len(us.outputs) {
		return fmt.Errorf("invalid output index: %d", outputIdx)
	}

	output := &us.outputs[outputIdx]
	output.Active = !output.Active
	us.MarkPending()
	return nil
}

// ApplyAllChanges writes all staged output changes to the KDL config file and
// sends niri msg commands to make them take effect in the running session.
func (us *UpdateState) ApplyAllChanges(kdlManager *KDLManager) error {
	for i := range us.outputs {
		output := &us.outputs[i]

		cfg := &NiriOutputConfig{
			Name:        output.Name,
			Off:         !output.Active,
			HasPosition: true,
			PositionX:   int(output.X),
			PositionY:   int(output.Y),
		}

		if output.Active {
			cfg.Scale = output.Scale
			cfg.Transform = transformToString(output.Transform)
			if output.Current >= 0 && output.Current < len(output.Modes) {
				mode := output.Modes[output.Current]
				cfg.Mode = formatModeString(mode.Width, mode.Height, mode.RefreshRate)
			}
		}

		// Write to KDL config file (persistent)
		if err := kdlManager.WriteOutput(cfg); err != nil {
			return fmt.Errorf("failed to write config for %s: %w", output.Name, err)
		}

		// Apply via niri msg (immediate visual feedback)
		if err := ApplyOutputTemporarily(cfg); err != nil {
			// Non-fatal: config is saved even if live apply fails
			fmt.Fprintf(os.Stderr, "Warning: live apply for %s: %v\n", output.Name, err)
		}
	}

	us.hasPending = false
	return nil
}

// RevertAllChanges sends niri msg commands to restore every output to its
// original state at the time nirimon was launched. Does NOT touch the KDL file.
func (us *UpdateState) RevertAllChanges() {
	for _, output := range us.original {
		cfg := &NiriOutputConfig{
			Name:        output.Name,
			Off:         !output.Active,
			HasPosition: true,
			PositionX:   int(output.X),
			PositionY:   int(output.Y),
		}
		if output.Active {
			cfg.Scale = output.Scale
			cfg.Transform = transformToString(output.Transform)
			if output.Current >= 0 && output.Current < len(output.Modes) {
				mode := output.Modes[output.Current]
				cfg.Mode = formatModeString(mode.Width, mode.Height, mode.RefreshRate)
			}
		}
		if err := ApplyOutputTemporarily(cfg); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: revert for %s: %v\n", output.Name, err)
		}
	}
}

// ToggleVRR toggles VRR for an output
// Note: VRR is not yet supported in Niri KDL config, so this is a no-op
func (us *UpdateState) ToggleVRR(outputIdx int) error {
	if outputIdx < 0 || outputIdx >= len(us.outputs) {
		return fmt.Errorf("invalid output index: %d", outputIdx)
	}
	// VRR is not yet configurable via KDL, so just toggle in memory
	// In the future, this can be updated when Niri supports VRR config
	output := &us.outputs[outputIdx]
	output.VRREnabled = !output.VRREnabled
	return nil
}

// applySnapping applies snapping logic to new coordinates
func (us *UpdateState) applySnapping(outputIdx int, x, y int32, gridSize int, snapMode SnapMode) (int32, int32) {
	switch snapMode {
	case SnapGrid:
		return us.snapToGrid(x, y, int32(gridSize))
	case SnapEdges:
		return us.snapToEdges(outputIdx, x, y)
	case SnapCenters:
		return us.snapToCenters(outputIdx, x, y)
	default:
		return x, y
	}
}

// snapToGrid snaps coordinates to a grid
func (us *UpdateState) snapToGrid(x, y int32, gridSize int32) (int32, int32) {
	return (x / gridSize) * gridSize, (y / gridSize) * gridSize
}

// snapToEdges snaps the output to edges of other outputs
func (us *UpdateState) snapToEdges(outputIdx int, x, y int32) (int32, int32) {
	const threshold int32 = 20

	width := int32(us.getOutputLogicalWidth(outputIdx))
	height := int32(us.getOutputLogicalHeight(outputIdx))

	snapX, snapY := x, y
	minSnapX, minSnapY := int32(0x7FFFFFFF), int32(0x7FFFFFFF)

	// Check against other outputs
	for i, other := range us.outputs {
		if i == outputIdx || !other.Active {
			continue
		}

		otherWidth := int32(us.getOutputLogicalWidth(i))
		otherHeight := int32(us.getOutputLogicalHeight(i))

		// Right edge to left edge
		dx := (other.X + otherWidth) - x
		if dx >= 0 && dx < threshold && dx < minSnapX {
			snapX = other.X + otherWidth
			minSnapX = dx
		}

		// Left edge to right edge
		dx = x - (other.X + otherWidth)
		if dx >= 0 && dx < threshold && dx < minSnapX {
			snapX = other.X + otherWidth - width
			minSnapX = dx
		}

		// Bottom edge to top edge
		dy := (other.Y + otherHeight) - y
		if dy >= 0 && dy < threshold && dy < minSnapY {
			snapY = other.Y + otherHeight
			minSnapY = dy
		}

		// Top edge to bottom edge
		dy = y - (other.Y + otherHeight)
		if dy >= 0 && dy < threshold && dy < minSnapY {
			snapY = other.Y + otherHeight - height
			minSnapY = dy
		}
	}

	if minSnapX < threshold {
		x = snapX
	}
	if minSnapY < threshold {
		y = snapY
	}

	return x, y
}

// snapToCenters snaps the output to the center of other outputs
func (us *UpdateState) snapToCenters(outputIdx int, x, y int32) (int32, int32) {
	const threshold int32 = 20

	width := int32(us.getOutputLogicalWidth(outputIdx))
	height := int32(us.getOutputLogicalHeight(outputIdx))

	snapX, snapY := x, y
	minSnapX, minSnapY := int32(0x7FFFFFFF), int32(0x7FFFFFFF)

	// Check against other outputs
	for i, other := range us.outputs {
		if i == outputIdx || !other.Active {
			continue
		}

		otherWidth := int32(us.getOutputLogicalWidth(i))
		otherHeight := int32(us.getOutputLogicalHeight(i))

		// Vertical center alignment
		otherCenterX := other.X + otherWidth/2
		thisCenterX := x + width/2
		dx := otherCenterX - thisCenterX
		if dx < 0 {
			dx = -dx
		}
		if dx < threshold && dx < minSnapX {
			snapX = otherCenterX - width/2
			minSnapX = dx
		}

		// Horizontal center alignment
		otherCenterY := other.Y + otherHeight/2
		thisCenterY := y + height/2
		dy := otherCenterY - thisCenterY
		if dy < 0 {
			dy = -dy
		}
		if dy < threshold && dy < minSnapY {
			snapY = otherCenterY - height/2
			minSnapY = dy
		}
	}

	if minSnapX < threshold {
		x = snapX
	}
	if minSnapY < threshold {
		y = snapY
	}

	return x, y
}

// getOutputLogicalWidth returns the logical width of an output
func (us *UpdateState) getOutputLogicalWidth(idx int) int {
	output := &us.outputs[idx]
	if output.Current >= 0 && output.Current < len(output.Modes) {
		mode := output.Modes[output.Current]
		return int(float64(mode.Width) / output.Scale)
	}
	return 1920 // Default fallback
}

// getOutputLogicalHeight returns the logical height of an output
func (us *UpdateState) getOutputLogicalHeight(idx int) int {
	output := &us.outputs[idx]
	if output.Current >= 0 && output.Current < len(output.Modes) {
		mode := output.Modes[output.Current]
		return int(float64(mode.Height) / output.Scale)
	}
	return 1080 // Default fallback
}

// RefreshOutputs fetches the latest output state from Niri
func (us *UpdateState) RefreshOutputs(ipc *NiriIPC) error {
	outputs, err := ipc.GetOutputs()
	if err != nil {
		return fmt.Errorf("failed to refresh outputs: %w", err)
	}
	us.outputs = outputs
	return nil
}

// GetOutputs returns the current outputs
func (us *UpdateState) GetOutputs() []Output {
	return us.outputs
}
