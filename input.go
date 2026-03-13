package main

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Model represents the main TUI application state
type Model struct {
	config         *Config
	ipc            *NiriIPC
	updateState    *UpdateState
	profileManager *ProfileManager
	view           *TUIView

	// Backup state
	backupPath       string // path to KDL backup created at startup
	backupConfigPath string // path to the original KDL config file

	// Apply/save state
	hasApplied bool // true once 'a' has been pressed (changes live in Niri)
	hasSaved   bool // true once 's'/profile-save has been pressed (changes in KDL)

	// Pending-quit: require second 'q' to quit with unsaved changes
	pendingQuit bool

	// UI State
	selectedOutputIdx    int
	gridSize             int
	snapMode             SnapMode
	viewMode             ViewMode
	selectedModeIdx      int
	selectedTransformIdx int

	// Dialog states
	showModeSelector      bool
	showScaleSelector     bool
	showTransformSelector bool
	showProfileDialog     bool
	showDeleteDialog      bool

	// Messages
	statusMessage      string
	statusMessageTimer int

	width  int
	height int
}

type ViewMode int

const (
	ViewNormal ViewMode = iota
	ViewModeSelector
	ViewScaleSelector
	ViewTransformSelector
	ViewProfileDialog
	ViewDeleteDialog
	ViewHelp
)

// NewModel creates a new TUI model
func NewModel(config *Config, ipc *NiriIPC, updateState *UpdateState, profileManager *ProfileManager, backupPath, backupConfigPath string) Model {
	return Model{
		config:             config,
		ipc:                ipc,
		updateState:        updateState,
		profileManager:     profileManager,
		view:               NewTUIView(80, 24),
		backupPath:         backupPath,
		backupConfigPath:   backupConfigPath,
		selectedOutputIdx:  0,
		gridSize:           config.DefaultGridSize,
		snapMode:           config.DefaultSnapMode,
		viewMode:           ViewNormal,
		statusMessage:      "Welcome to nirimon! Press '?' for help, 'a' to apply, 's' to save, 'q' to quit.",
		statusMessageTimer: 300,
		width:              80,
		height:             24,
	}
}

// Init initializes the model
func (m Model) Init() tea.Cmd {
	return nil
}

// Update handles messages and state updates
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.view = NewTUIView(msg.Width, msg.Height)

	case tea.KeyMsg:
		key := msg.String()

		// Handle global quit — warn if there are staged but unapplied changes
		if key == "q" || key == "ctrl+c" {
			if m.updateState.HasPendingChanges() && !m.hasSaved {
				if m.pendingQuit {
					// Second q: just quit (KDL was never modified without 'a')
					return m, tea.Quit
				}
				m.pendingQuit = true
				m.statusMessage = "Unsaved changes! Press 'q' again to quit anyway, or 'a' to apply & save first."
				m.statusMessageTimer = 500
				return m, nil
			}
			return m, tea.Quit
		}

		// Any key other than q clears the pending-quit flag
		m.pendingQuit = false

		// Handle mode-specific keys
		if m.viewMode == ViewHelp {
			// Any key returns from help to normal view
			m.viewMode = ViewNormal
			m.statusMessage = ""
			m.statusMessageTimer = 0
		} else if m.viewMode == ViewModeSelector {
			m = m.handleModeSelector(key)
		} else if m.viewMode == ViewTransformSelector {
			m = m.handleTransformSelector(key)
		} else if m.viewMode == ViewScaleSelector {
			m = m.handleScaleSelector(key)
		} else {
			// ViewNormal and other modes
			m = m.handleNormalMode(key)
		}
	}

	if m.statusMessageTimer > 0 {
		m.statusMessageTimer--
	}

	return m, nil
}

// handleNormalMode handles input in normal view mode
func (m Model) handleNormalMode(key string) Model {
	switch key {
	case "?":
		// Show full help - we'll add a help view mode
		m.statusMessage = "Press ? again to close help, or any other key to return to normal"
		m.statusMessageTimer = 500
		m.viewMode = ViewHelp

	case "tab":
		if len(m.updateState.GetOutputs()) > 0 {
			m.selectedOutputIdx = (m.selectedOutputIdx + 1) % len(m.updateState.GetOutputs())
		}

	case "shift+tab":
		if len(m.updateState.GetOutputs()) > 0 {
			m.selectedOutputIdx--
			if m.selectedOutputIdx < 0 {
				m.selectedOutputIdx = len(m.updateState.GetOutputs()) - 1
			}
		}

	case "up":
		outputs := m.updateState.GetOutputs()
		if m.selectedOutputIdx < len(outputs) && outputs[m.selectedOutputIdx].Active {
			err := m.updateState.MoveOutput(m.selectedOutputIdx, 0, -1, m.gridSize, m.snapMode)
			if err != nil {
				m.statusMessage = "Error: " + err.Error()
			} else {
				m.statusMessage = "Moved monitor up"
			}
			m.statusMessageTimer = 50
		}

	case "down":
		outputs := m.updateState.GetOutputs()
		if m.selectedOutputIdx < len(outputs) && outputs[m.selectedOutputIdx].Active {
			err := m.updateState.MoveOutput(m.selectedOutputIdx, 0, 1, m.gridSize, m.snapMode)
			if err != nil {
				m.statusMessage = "Error: " + err.Error()
			} else {
				m.statusMessage = "Moved monitor down"
			}
			m.statusMessageTimer = 50
		}

	case "left":
		outputs := m.updateState.GetOutputs()
		if m.selectedOutputIdx < len(outputs) && outputs[m.selectedOutputIdx].Active {
			err := m.updateState.MoveOutput(m.selectedOutputIdx, -1, 0, m.gridSize, m.snapMode)
			if err != nil {
				m.statusMessage = "Error: " + err.Error()
			} else {
				m.statusMessage = "Moved monitor left"
			}
			m.statusMessageTimer = 50
		}

	case "right":
		outputs := m.updateState.GetOutputs()
		if m.selectedOutputIdx < len(outputs) && outputs[m.selectedOutputIdx].Active {
			err := m.updateState.MoveOutput(m.selectedOutputIdx, 1, 0, m.gridSize, m.snapMode)
			if err != nil {
				m.statusMessage = "Error: " + err.Error()
			} else {
				m.statusMessage = "Moved monitor right"
			}
			m.statusMessageTimer = 50
		}

	case "k":
		outputs := m.updateState.GetOutputs()
		if m.selectedOutputIdx < len(outputs) && outputs[m.selectedOutputIdx].Active {
			err := m.updateState.MoveOutput(m.selectedOutputIdx, 0, -1, m.gridSize, m.snapMode)
			if err != nil {
				m.statusMessage = "Error: " + err.Error()
			} else {
				m.statusMessage = "Moved monitor up"
			}
			m.statusMessageTimer = 50
		}

	case "j":
		outputs := m.updateState.GetOutputs()
		if m.selectedOutputIdx < len(outputs) && outputs[m.selectedOutputIdx].Active {
			err := m.updateState.MoveOutput(m.selectedOutputIdx, 0, 1, m.gridSize, m.snapMode)
			if err != nil {
				m.statusMessage = "Error: " + err.Error()
			} else {
				m.statusMessage = "Moved monitor down"
			}
			m.statusMessageTimer = 50
		}

	case "h":
		outputs := m.updateState.GetOutputs()
		if m.selectedOutputIdx < len(outputs) && outputs[m.selectedOutputIdx].Active {
			err := m.updateState.MoveOutput(m.selectedOutputIdx, -1, 0, m.gridSize, m.snapMode)
			if err != nil {
				m.statusMessage = "Error: " + err.Error()
			} else {
				m.statusMessage = "Moved monitor left"
			}
			m.statusMessageTimer = 50
		}

	case "l":
		outputs := m.updateState.GetOutputs()
		if m.selectedOutputIdx < len(outputs) && outputs[m.selectedOutputIdx].Active {
			err := m.updateState.MoveOutput(m.selectedOutputIdx, 1, 0, m.gridSize, m.snapMode)
			if err != nil {
				m.statusMessage = "Error: " + err.Error()
			} else {
				m.statusMessage = "Moved monitor right"
			}
			m.statusMessageTimer = 50
		}

	case "shift+up":
		outputs := m.updateState.GetOutputs()
		if m.selectedOutputIdx < len(outputs) && outputs[m.selectedOutputIdx].Active {
			err := m.updateState.MoveOutput(m.selectedOutputIdx, 0, -10, m.gridSize, m.snapMode)
			if err != nil {
				m.statusMessage = "Error: " + err.Error()
			}
			m.statusMessageTimer = 50
		}

	case "shift+down":
		outputs := m.updateState.GetOutputs()
		if m.selectedOutputIdx < len(outputs) && outputs[m.selectedOutputIdx].Active {
			err := m.updateState.MoveOutput(m.selectedOutputIdx, 0, 10, m.gridSize, m.snapMode)
			if err != nil {
				m.statusMessage = "Error: " + err.Error()
			}
			m.statusMessageTimer = 50
		}

	case "shift+left":
		outputs := m.updateState.GetOutputs()
		if m.selectedOutputIdx < len(outputs) && outputs[m.selectedOutputIdx].Active {
			err := m.updateState.MoveOutput(m.selectedOutputIdx, -10, 0, m.gridSize, m.snapMode)
			if err != nil {
				m.statusMessage = "Error: " + err.Error()
			}
			m.statusMessageTimer = 50
		}

	case "shift+right":
		outputs := m.updateState.GetOutputs()
		if m.selectedOutputIdx < len(outputs) && outputs[m.selectedOutputIdx].Active {
			err := m.updateState.MoveOutput(m.selectedOutputIdx, 10, 0, m.gridSize, m.snapMode)
			if err != nil {
				m.statusMessage = "Error: " + err.Error()
			}
			m.statusMessageTimer = 50
		}

	case "r":
		m.viewMode = ViewModeSelector
		m.selectedModeIdx = 0
		m.statusMessage = "Mode selector - Select resolution"
		m.statusMessageTimer = 200

	case "s":
		m.viewMode = ViewScaleSelector
		m.statusMessage = "Scale selector - Adjust scale/DPI"
		m.statusMessageTimer = 200

	case "t":
		m.viewMode = ViewTransformSelector
		m.selectedTransformIdx = 0
		m.statusMessage = "Transform selector - Select rotation"
		m.statusMessageTimer = 200

	case "a":
		// Apply all staged changes to Niri (live via niri msg) + write to KDL
		err := m.updateState.ApplyAllChanges(m.updateState.kdlManager)
		if err != nil {
			m.statusMessage = "Apply error: " + err.Error()
		} else {
			m.hasApplied = true
			m.hasSaved = true
			m.statusMessage = "✓ Changes applied and saved to config"
		}
		m.statusMessageTimer = 300

	case "z":
		// Revert staged changes: restore in-memory state to original
		original := m.updateState.original
		restored := make([]Output, len(original))
		copy(restored, original)
		m.updateState.outputs = restored
		m.updateState.hasPending = false
		m.hasApplied = false
		m.hasSaved = false
		m.statusMessage = "Changes reverted to original"
		m.statusMessageTimer = 200

	case "v":
		err := m.updateState.ToggleVRR(m.selectedOutputIdx)
		if err != nil {
			m.statusMessage = "Error: " + err.Error()
		} else {
			outputs := m.updateState.GetOutputs()
			if m.selectedOutputIdx < len(outputs) {
				vrrStr := "off"
				if outputs[m.selectedOutputIdx].VRREnabled {
					vrrStr = "on"
				}
				m.statusMessage = "VRR toggled: " + vrrStr
			}
		}
		m.statusMessageTimer = 200

	case " ":
		err := m.updateState.ToggleActive(m.selectedOutputIdx)
		if err != nil {
			m.statusMessage = "Error: " + err.Error()
		} else {
			outputs := m.updateState.GetOutputs()
			if m.selectedOutputIdx < len(outputs) {
				statusStr := "disabled"
				if outputs[m.selectedOutputIdx].Active {
					statusStr = "enabled"
				}
				m.statusMessage = "Output " + statusStr
			}
		}
		m.statusMessageTimer = 200

	case "g":
		// Cycle through grid sizes
		gridSizes := []int{1, 8, 16, 32, 64}
		for i, size := range gridSizes {
			if m.gridSize == size {
				m.gridSize = gridSizes[(i+1)%len(gridSizes)]
				break
			}
		}
		m.statusMessage = "Grid size: " + string(rune('0'+m.gridSize/10)) + string(rune('0'+m.gridSize%10))
		m.statusMessageTimer = 150

	case "m":
		// Cycle through snap modes
		m.snapMode = SnapMode((m.snapMode + 1) % 4)
		m.statusMessage = "Snap mode: " + m.snapMode.String()
		m.statusMessageTimer = 150

	case "p":
		m.statusMessage = "Profile saving not yet implemented"
		m.statusMessageTimer = 200

	case "o":
		m.statusMessage = "Profile loading not yet implemented"
		m.statusMessageTimer = 200

	case "f5":
		err := m.updateState.RefreshOutputs(m.ipc)
		if err != nil {
			m.statusMessage = "Error refreshing: " + err.Error()
		} else {
			m.statusMessage = "Refreshed output status"
		}
		m.statusMessageTimer = 200

	case "esc":
		m.statusMessage = ""
		m.statusMessageTimer = 0
	}

	return m
}

// handleModeSelector handles input in mode selector
func (m Model) handleModeSelector(key string) Model {
	outputs := m.updateState.GetOutputs()
	if m.selectedOutputIdx >= len(outputs) {
		return m
	}

	switch key {
	case "up":
		if m.selectedModeIdx > 0 {
			m.selectedModeIdx--
		}

	case "down":
		if m.selectedModeIdx < len(outputs[m.selectedOutputIdx].Modes)-1 {
			m.selectedModeIdx++
		}

	case "enter":
		err := m.updateState.SetMode(m.selectedOutputIdx, m.selectedModeIdx)
		if err != nil {
			m.statusMessage = "Error: " + err.Error()
		} else {
			m.statusMessage = "Resolution applied"
		}
		m.viewMode = ViewNormal
		m.statusMessageTimer = 200

	case "esc":
		m.viewMode = ViewNormal
		m.statusMessage = "Cancelled"
		m.statusMessageTimer = 100
	}

	return m
}

// handleScaleSelector handles input in scale selector
func (m Model) handleScaleSelector(key string) Model {
	outputs := m.updateState.GetOutputs()
	if m.selectedOutputIdx >= len(outputs) {
		return m
	}

	currentOutput := &outputs[m.selectedOutputIdx]
	scales := []float64{0.5, 0.75, 1.0, 1.25, 1.5, 1.75, 2.0, 2.5, 3.0}

	switch key {
	case "up":
		// Find closest scale lower than current
		for i := len(scales) - 1; i >= 0; i-- {
			if scales[i] < currentOutput.Scale {
				err := m.updateState.SetScale(m.selectedOutputIdx, scales[i])
				if err != nil {
					m.statusMessage = "Error: " + err.Error()
				} else {
					m.statusMessage = "Scale adjusted"
				}
				m.statusMessageTimer = 200
				break
			}
		}

	case "down":
		// Find closest scale higher than current
		for i := 0; i < len(scales); i++ {
			if scales[i] > currentOutput.Scale {
				err := m.updateState.SetScale(m.selectedOutputIdx, scales[i])
				if err != nil {
					m.statusMessage = "Error: " + err.Error()
				} else {
					m.statusMessage = "Scale adjusted"
				}
				m.statusMessageTimer = 200
				break
			}
		}

	case "minus", "-":
		err := m.updateState.AdjustScale(m.selectedOutputIdx, -0.05)
		if err != nil {
			m.statusMessage = "Error: " + err.Error()
		}
		m.statusMessageTimer = 150

	case "plus", "+", "=":
		err := m.updateState.AdjustScale(m.selectedOutputIdx, 0.05)
		if err != nil {
			m.statusMessage = "Error: " + err.Error()
		}
		m.statusMessageTimer = 150

	case "enter":
		m.viewMode = ViewNormal
		m.statusMessage = "Scale adjustment complete"
		m.statusMessageTimer = 150

	case "esc":
		m.viewMode = ViewNormal
		m.statusMessage = "Cancelled"
		m.statusMessageTimer = 100
	}

	return m
}

// handleTransformSelector handles input in transform selector
func (m Model) handleTransformSelector(key string) Model {
	switch key {
	case "up":
		if m.selectedTransformIdx > 0 {
			m.selectedTransformIdx--
		}

	case "down":
		if m.selectedTransformIdx < 7 {
			m.selectedTransformIdx++
		}

	case "enter":
		err := m.updateState.SetTransform(m.selectedOutputIdx, Transform(m.selectedTransformIdx))
		if err != nil {
			m.statusMessage = "Error: " + err.Error()
		} else {
			m.statusMessage = "Rotation applied"
		}
		m.viewMode = ViewNormal
		m.statusMessageTimer = 200

	case "esc":
		m.viewMode = ViewNormal
		m.statusMessage = "Cancelled"
		m.statusMessageTimer = 100
	}

	return m
}

// View renders the TUI
func (m Model) View() string {
	outputs := m.updateState.GetOutputs()

	var selectedOutput *Output
	if m.selectedOutputIdx >= 0 && m.selectedOutputIdx < len(outputs) {
		selectedOutput = &outputs[m.selectedOutputIdx]
	}

	// Main layout
	layout := ""

	// Header — plain left-aligned title, no fixed-width decoration
	layout += lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("12")).
		Render("nirimon") + "\n\n"

	// Render based on view mode
	switch m.viewMode {
	case ViewHelp:
		layout += m.view.RenderHelp()
		layout += "\n"
		layout += lipgloss.NewStyle().Foreground(lipgloss.Color("8")).Render("Press any key to return to normal view")
		layout += "\n"

	case ViewNormal:
		layout += m.view.RenderMonitorLayout(outputs, m.selectedOutputIdx, m.gridSize, m.snapMode)
		layout += "\n"
		layout += m.view.RenderOutputsList(outputs, m.selectedOutputIdx)
		layout += "\n\n"

		// Status bar with terminal width awareness
		layout += m.view.RenderStatusBar(selectedOutput, m.selectedOutputIdx, len(outputs), m.gridSize, m.snapMode, m.width)
		layout += "\n\n"

		// Show pending/saved state indicator
		layout += m.view.RenderChangeIndicator(m.updateState.HasPendingChanges(), m.hasApplied, m.hasSaved)
		layout += "\n"

		// Show compact key hints by default
		layout += m.view.RenderKeyHints()
		layout += "\n"

		// Show status message if present
		if m.statusMessageTimer > 0 {
			style := lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
			if m.pendingQuit {
				style = lipgloss.NewStyle().Foreground(lipgloss.Color("1")).Bold(true)
			}
			layout += style.Render(m.statusMessage) + "\n"
		}

	case ViewModeSelector:
		if selectedOutput != nil {
			layout += m.view.RenderModeSelector(selectedOutput, m.selectedModeIdx)
		}
		layout += "\n"

	case ViewTransformSelector:
		if selectedOutput != nil {
			layout += m.view.RenderTransformSelector(selectedOutput, m.selectedTransformIdx)
		}
		layout += "\n"

	case ViewScaleSelector:
		if selectedOutput != nil {
			layout += m.view.RenderScaleSelector(selectedOutput)
		}
		layout += "\n"
	}

	return layout
}
