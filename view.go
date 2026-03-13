package main

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
)

// TUIView handles rendering of the terminal interface
type TUIView struct {
	width  int
	height int
}

// NewTUIView creates a new TUI view
func NewTUIView(width, height int) *TUIView {
	return &TUIView{
		width:  width,
		height: height,
	}
}

// RenderMonitorLayout renders the monitor desk map
func (v *TUIView) RenderMonitorLayout(outputs []Output, selectedIdx int, gridSize int, snapMode SnapMode) string {
	// Calculate bounds of all monitors
	var minX, maxX, minY, maxY int32
	minX, maxX, minY, maxY = 0x7FFFFFFF, -0x7FFFFFFF, 0x7FFFFFFF, -0x7FFFFFFF

	for _, output := range outputs {
		if !output.Active {
			continue
		}

		width := int32(1920)
		height := int32(1080)
		if output.Current >= 0 && output.Current < len(output.Modes) {
			mode := output.Modes[output.Current]
			width = int32(mode.Width)
			height = int32(mode.Height)
		}

		if output.X < minX {
			minX = output.X
		}
		if output.X+width > maxX {
			maxX = output.X + width
		}
		if output.Y < minY {
			minY = output.Y
		}
		if output.Y+height > maxY {
			maxY = output.Y + height
		}
	}

	// Add padding
	const padding = 100
	minX -= padding
	maxX += padding
	minY -= padding
	maxY += padding

	// Create canvas
	canvasWidth := 80
	canvasHeight := 24
	scale := float64(maxX-minX) / float64(canvasWidth)
	if sy := float64(maxY-minY) / float64(canvasHeight); sy > scale {
		scale = sy
	}

	canvas := make([][]string, canvasHeight)
	for i := range canvas {
		canvas[i] = make([]string, canvasWidth)
		for j := range canvas[i] {
			canvas[i][j] = " "
		}
	}

	// Draw monitors
	for idx, output := range outputs {
		if !output.Active {
			continue
		}

		width := 1920
		height := 1080
		if output.Current >= 0 && output.Current < len(output.Modes) {
			mode := output.Modes[output.Current]
			width = int(mode.Width)
			height = int(mode.Height)
		}

		// Convert to canvas coordinates
		canvasX := int(float64(output.X-minX) / scale)
		canvasY := int(float64(output.Y-minY) / scale)
		canvasW := int(float64(width) / scale)
		canvasH := int(float64(height) / scale)

		// Clamp to canvas
		if canvasX < 0 {
			canvasW += canvasX
			canvasX = 0
		}
		if canvasY < 0 {
			canvasH += canvasY
			canvasY = 0
		}
		if canvasX+canvasW > canvasWidth {
			canvasW = canvasWidth - canvasX
		}
		if canvasY+canvasH > canvasHeight {
			canvasH = canvasHeight - canvasY
		}

		if canvasW <= 0 || canvasH <= 0 {
			continue
		}

		// Draw monitor box
		char := "·"
		if idx == selectedIdx {
			char = "█"
		}

		for y := canvasY; y < canvasY+canvasH && y < canvasHeight; y++ {
			for x := canvasX; x < canvasX+canvasW && x < canvasWidth; x++ {
				canvas[y][x] = char
			}
		}

		// Draw label
		label := fmt.Sprintf("%s %dx%d", output.Name, width, height)
		if len(label) > canvasW-2 {
			label = label[:canvasW-2]
		}
		labelX := canvasX + 1
		labelY := canvasY + 1
		if labelY < canvasHeight && labelX+len(label) <= canvasWidth {
			for i, c := range label {
				if labelX+i < canvasWidth {
					canvas[labelY][labelX+i] = string(c)
				}
			}
		}
	}

	// Build output
	output := "\n"
	for _, row := range canvas {
		output += "  " + lipgloss.JoinHorizontal(lipgloss.Top, row...) + "\n"
	}

	return output
}

// RenderStatusBar renders the status bar with current information
// Responsive to terminal width with automatic line wrapping
func (v *TUIView) RenderStatusBar(selectedOutput *Output, selectedIdx int, totalOutputs int, gridSize int, snapMode SnapMode, width int) string {
	if selectedOutput == nil || !selectedOutput.Active {
		status := fmt.Sprintf("No output selected | Grid: %d | Snap: %s", gridSize, snapMode.String())
		
		// Wrap if needed
		if len(status) > width-4 {
			status = fmt.Sprintf("Grid: %d | Snap: %s", gridSize, snapMode.String())
		}
		
		return lipgloss.NewStyle().Foreground(lipgloss.Color("7")).Render(status)
	}

	modeStr := "OFF"
	if selectedOutput.Current >= 0 && selectedOutput.Current < len(selectedOutput.Modes) {
		mode := selectedOutput.Modes[selectedOutput.Current]
		modeStr = fmt.Sprintf("%dx%d@%.1fHz", mode.Width, mode.Height, float32(mode.RefreshRate)/1000)
	}

	vrrStr := "off"
	if selectedOutput.VRREnabled {
		vrrStr = "on"
	}

	// Build status with responsive formatting
	var status string
	if width < 120 {
		// Narrow: abbreviated format on 2 lines
		status = fmt.Sprintf("%s [%d/%d] | %s | Scale: %.2f | Pos: (%d,%d)\n"+
			"Transform: %s | VRR: %s | Grid: %d | Snap: %s",
			selectedOutput.Name, selectedIdx+1, totalOutputs, modeStr, selectedOutput.Scale,
			selectedOutput.X, selectedOutput.Y, selectedOutput.Transform.String(), vrrStr, gridSize, snapMode.String())
	} else {
		// Wide: single line format
		status = fmt.Sprintf("%s [%d/%d] | %s | Scale: %.2f | Pos: (%d,%d) | Transform: %s | VRR: %s | Grid: %d | Snap: %s",
			selectedOutput.Name, selectedIdx+1, totalOutputs, modeStr, selectedOutput.Scale,
			selectedOutput.X, selectedOutput.Y, selectedOutput.Transform.String(), vrrStr, gridSize, snapMode.String())
	}

	return lipgloss.NewStyle().Foreground(lipgloss.Color("2")).Render(status)
}

// RenderChangeIndicator shows the current staged/applied/saved state
func (v *TUIView) RenderChangeIndicator(hasPending, hasApplied, hasSaved bool) string {
	var indicator string
	switch {
	case hasSaved:
		indicator = "● Saved — changes written to config"
		return lipgloss.NewStyle().Foreground(lipgloss.Color("2")).Bold(true).Render(indicator)
	case hasPending:
		indicator = "○ Unsaved changes — press 'a' to apply & save, 'z' to revert"
		return lipgloss.NewStyle().Foreground(lipgloss.Color("11")).Render(indicator)
	default:
		indicator = "○ No changes"
		return lipgloss.NewStyle().Foreground(lipgloss.Color("8")).Render(indicator)
	}
}

// RenderHelp renders the full help text with keyboard shortcuts (for ? key)
func (v *TUIView) RenderHelp() string {
	help := `
  ┌─ NAVIGATION ─────────────────────────────────────────────────────────┐
  │ Tab/Shift+Tab: Cycle outputs  ↑↓←→: Move selected 1px  Shift+Arrow: Move 10px │
  └───────────────────────────────────────────────────────────────────────┘
  
  ┌─ CONFIGURATION ───────────────────────────────────────────────────────┐
  │ R: Resolution/Refresh Rate  S: Scale (±0.05)  T: Rotation/Transform   │
  │ V: Toggle VRR  Space: Enable/Disable Output  G: Grid Size             │
  │ M: Snap Mode (None/Edges/Centers/Grid)                                │
  └───────────────────────────────────────────────────────────────────────┘
  
  ┌─ APPLY / SAVE ────────────────────────────────────────────────────────┐
  │ A: Apply & Save all changes to Niri config                            │
  │ Z: Undo — revert all staged changes back to original                  │
  └───────────────────────────────────────────────────────────────────────┘
  
  ┌─ PROFILES ────────────────────────────────────────────────────────────┐
  │ P: Save Profile  O: Load Profile  D: Delete Profile                   │
  └───────────────────────────────────────────────────────────────────────┘
  
  ┌─ OTHER ───────────────────────────────────────────────────────────────┐
  │ F5: Refresh  Q: Quit (press twice to revert applied-but-unsaved)      │
  └───────────────────────────────────────────────────────────────────────┘
`
	return lipgloss.NewStyle().Foreground(lipgloss.Color("8")).Render(help)
}

// RenderKeyHints renders compact key hints that fit in the status area
// Responsive to terminal width with automatic line wrapping
func (v *TUIView) RenderKeyHints() string {
	// Build hints with responsive wrapping based on terminal width
	var hints string
	
	if v.width < 100 {
		// Narrow terminal: 2 lines of hints
		hints = lipgloss.NewStyle().Foreground(lipgloss.Color("8")).Render(
			"Tab: cycle | ↑↓←→/hjkl: move | R: res | S: scale | T: rotate | V: vrr | Space: toggle\n" +
			"G: grid | M: snap | A: apply+save | Z: undo | P: profile | O: load | ?: help | Q: quit",
		)
	} else if v.width < 140 {
		// Medium terminal: 2 lines of hints
		hints = lipgloss.NewStyle().Foreground(lipgloss.Color("8")).Render(
			"Tab: cycle | ↑↓←→/hjkl: move | R: resolution | S: scale | T: rotate | V: vrr | Space: toggle\n" +
			"G: grid | M: snap | A: apply+save | Z: undo | P: save profile | O: load profile | F5: refresh | ?: help | Q: quit",
		)
	} else {
		// Wide terminal: single line
		hints = lipgloss.NewStyle().Foreground(lipgloss.Color("8")).Render(
			"Tab: cycle | ↑↓←→/hjkl: move | R: res | S: scale | T: rotate | V: vrr | Space: toggle | " +
			"G: grid | M: snap | A: apply+save | Z: undo | P: save | O: load | F5: refresh | ?: help | Q: quit",
		)
	}
	
	return hints
}

// RenderOutputsList renders a list of available outputs
func (v *TUIView) RenderOutputsList(outputs []Output, selectedIdx int) string {
	if len(outputs) == 0 {
		return lipgloss.NewStyle().Foreground(lipgloss.Color("1")).Render("No outputs detected!")
	}

	var lines []string
	for idx, output := range outputs {
		prefix := "  "
		if idx == selectedIdx {
			prefix = "> "
		}

		status := "OFF"
		if output.Active {
			if output.Current >= 0 && output.Current < len(output.Modes) {
				mode := output.Modes[output.Current]
				status = fmt.Sprintf("%dx%d@%.1fHz", mode.Width, mode.Height, float32(mode.RefreshRate)/1000)
			} else {
				status = "ON (no mode)"
			}
		}

		line := fmt.Sprintf("%s%-8s  %20s  Scale: %.2f  Pos: (%d,%d)",
			prefix, output.Name, status, output.Scale, output.X, output.Y)

		if idx == selectedIdx {
			line = lipgloss.NewStyle().Foreground(lipgloss.Color("11")).Bold(true).Render(line)
		}

		lines = append(lines, line)
	}

	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}

// RenderModeSelector renders a mode selection dialog
func (v *TUIView) RenderModeSelector(output *Output, selectedIdx int) string {
	if len(output.Modes) == 0 {
		return "No available modes"
	}

	title := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("11")).Render(
		fmt.Sprintf("  Select Mode for %s:", output.Name),
	)

	var lines []string
	lines = append(lines, title)

	for idx, mode := range output.Modes {
		prefix := "  "
		if idx == selectedIdx {
			prefix = "> "
		}

		isPreferred := ""
		if mode.IsPreferred {
			isPreferred = " (preferred)"
		}

		line := fmt.Sprintf("%s%dx%d@%.1fHz%s",
			prefix, mode.Width, mode.Height, float32(mode.RefreshRate)/1000, isPreferred)

		if idx == selectedIdx {
			line = lipgloss.NewStyle().Foreground(lipgloss.Color("11")).Bold(true).Render(line)
		}

		lines = append(lines, line)
	}

	lines = append(lines, "")
	lines = append(lines, "  ↑↓: Navigate  Enter: Select  Esc: Cancel")

	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}

// RenderScaleSelector renders a scale adjustment dialog
func (v *TUIView) RenderScaleSelector(output *Output) string {
	title := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("11")).Render(
		fmt.Sprintf("  Adjust Scale for %s (current: %.2f):", output.Name, output.Scale),
	)

	scales := []float64{0.5, 0.75, 1.0, 1.25, 1.5, 1.75, 2.0, 2.5, 3.0}
	var lines []string
	lines = append(lines, title)

	for _, scale := range scales {
		marker := "  "
		if scale == output.Scale {
			marker = "> "
		}

		scaleLine := fmt.Sprintf("%s%.2f", marker, scale)
		if scale == output.Scale {
			scaleLine = lipgloss.NewStyle().Foreground(lipgloss.Color("11")).Bold(true).Render(scaleLine)
		}
		lines = append(lines, scaleLine)
	}

	lines = append(lines, "")
	lines = append(lines, "  ↑↓: Navigate  Enter: Select  -/+: Fine Tune  Esc: Cancel")

	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}

// RenderTransformSelector renders a transform (rotation) selection dialog
func (v *TUIView) RenderTransformSelector(output *Output, selectedIdx int) string {
	title := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("11")).Render(
		fmt.Sprintf("  Select Rotation for %s:", output.Name),
	)

	transforms := []Transform{
		TransformNormal, Transform90, Transform180, Transform270,
		TransformFlipped, TransformFlipped90, TransformFlipped180, TransformFlipped270,
	}

	var lines []string
	lines = append(lines, title)

	for idx, transform := range transforms {
		prefix := "  "
		if idx == selectedIdx {
			prefix = "> "
		}

		line := fmt.Sprintf("%s%s", prefix, transform.String())
		if idx == selectedIdx {
			line = lipgloss.NewStyle().Foreground(lipgloss.Color("11")).Bold(true).Render(line)
		}
		lines = append(lines, line)
	}

	lines = append(lines, "")
	lines = append(lines, "  ↑↓: Navigate  Enter: Select  Esc: Cancel")

	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}
