# Nirimon Quick Start Guide

## Installation

### 1. Build from Source
```bash
cd ~/git/nirimon
go build -o nirimon .
sudo install -Dm755 nirimon /usr/local/bin/nirimon
```

### 2. Verify Installation
```bash
nirimon --version
# Output: nirimon v0.1.0
```

## First Run

### Launch Interactive Mode
```bash
nirimon
```

**You should see:**
- A visual desk map showing your monitors
- A list of connected outputs
- A status bar at the bottom
- Help hint at the very bottom

## Basic Workflow

### Step 1: Select a Monitor
```
Press Tab to cycle between monitors
The selected monitor appears highlighted in the layout
```

### Step 2: Move a Monitor
```
Use arrow keys or hjkl to move the selected monitor
- ↑/k: Move up
- ↓/j: Move down  
- ←/h: Move left
- →/l: Move right

Hold Shift for larger moves (10 grid units instead of 1)
```

### Step 3: Configure Display
```
Press 'r' to change resolution
  ↑↓: Navigate modes
  Enter: Apply
  Esc: Cancel

Press 's' to adjust scale/DPI
  -/+: Fine tune scale
  Esc: Done

Press 't' to rotate display
  ↑↓: Rotate (0°, 90°, 180°, 270°, etc.)
  Enter: Apply
```

### Step 4: Toggle Features
```
Press 'v' to toggle VRR (Variable Refresh Rate)
Press 'Space' to enable/disable output
Press 'g' to change grid size (1, 8, 16, 32, 64px)
Press 'm' to change snap mode (None, Edges, Centers, Grid)
```

### Step 5: Apply & Save Changes
```
All edits are staged — nothing is written until you confirm.

Press 'a' to apply and save (writes to KDL + sends live niri msg)
Press 'z' to revert all staged changes back to the loaded state

A status indicator in the UI shows:
  ○ No changes    — nothing staged
  ○ Unsaved       — staged changes not yet written
  ● Saved         — changes written to disk
```

### Step 6: Save a Profile
```
Press 'p' to save current layout as a named profile
Type profile name: "home"
Press Enter
```

### Step 7: Exit
```
Press 'q' or Ctrl+C to quit
If you have unsaved staged changes, you'll be warned.
Press 'q' again to force quit (KDL file is NOT modified on exit).
```

## Using Profiles

### Save Current Setup
```bash
nirimon  # Enter interactive mode
# ... configure monitors ...
p        # Press 'p' to save
# Type profile name and press Enter
q        # Quit
```

### Apply Saved Profile
```bash
# Later, quickly apply saved configuration:
nirimon --profile home

# Or in a script for automatic setup:
#!/bin/bash
nirimon --profile work
```

### List Available Profiles
```bash
nirimon --list-profiles

# JSON output:
# ["home", "work", "presentation"]
```

### View Current Layout
```bash
nirimon --active-profile

# JSON output with all monitor settings
```

## Common Tasks

### Arrange Monitors Side by Side
1. Press Tab to select first monitor
2. Position at (0, 0)
3. Move second monitor to the right (press →/l multiple times)
4. Align centers if needed using snap modes (press 'm')
5. Press 'a' to apply and save
6. Save as a profile with 'p'

### Rotate a Monitor
1. Tab to select monitor
2. Press 't' for transform selector
3. Select 90°, 180°, or 270°
4. Press Enter

### Change Monitor Resolution
1. Tab to select monitor
2. Press 'r' for resolution/mode picker
3. Navigate with ↑↓
4. Press Enter to apply

### Disable a Monitor
1. Tab to select monitor
2. Press Space to toggle active state
3. Monitor will turn off

### Quick Profile Switch
```bash
# In terminal during session:
nirimon --profile presentation

# Monitors instantly change to presentation layout
```

## Troubleshooting

### "NIRI_SOCKET not set"
Make sure Niri is running:
```bash
# Check if running under Niri
echo $NIRI_SOCKET

# If empty, start Niri first
# Or check your shell configuration
```

### Changes Not Applying
All changes are staged — press 'a' to write them:
```
In TUI, press 'a' to apply and save all staged changes
Press 'z' to revert staged changes without saving
Press F5 to refresh output status from Niri
```

### Monitor Position Not Saving
Profiles only save when you press 'p':
```
In TUI, press 'p' to enter profile save dialog
Type name and press Enter
```

### Can't Select Monitor
Make sure at least one monitor is active:
```
Press Space to enable a monitor
Then Tab to cycle through
```

## Advanced Tips

### Use Grid for Precision
```
Press 'g' to cycle grid sizes
Grid size 1: Ultra-precise positioning
Grid size 64: Rough alignment
```

### Smart Snapping
```
Press 'm' to cycle snap modes:
- None: No snapping
- Edges: Snap to monitor edges
- Centers: Snap to centers
- Grid: Snap to grid
```

### Keyboard-Only Operation
```
No mouse needed! Use:
- Tab/Shift+Tab: Navigate
- ↑↓←→/hjkl: Move
- r/s/t/v: Configure
- Space: Toggle
- p/o/d: Profiles
- ?/q: Help/Quit
```

## Getting Help

```bash
# Show version
nirimon --version

# Show help in terminal
nirimon help

# Show help in TUI (press ?)
nirimon
# Then press ?
```

## Example: Home Setup

```bash
# 1. Start nirimon
nirimon

# 2. Configure monitors
# - Press Tab until first monitor is selected
# - Move it to position using arrow keys
# - Press 'r' to set resolution
# - Press 's' if you need to adjust scale
# - Tab to next monitor
# - Position and configure it
# - Repeat for all monitors

# 3. Save as "home" profile
# - Press 'p'
# - Type: home
# - Press Enter

# 4. Quit
# - Press 'q'

# Next time, just run:
nirimon --profile home
```

## Example: Work Setup with Different Resolution

```bash
# Create a work profile with different resolutions/scale:
nirimon
Tab           # Select first monitor
r             # Change resolution
# ↑↓ to select 2560x1440@60Hz
Enter         # Apply

Tab           # Select second monitor
s             # Adjust scale
# + to increase scale to 1.5x
Esc           # Done

p             # Save profile
# Type: work
# Enter

q             # Quit

# Later:
nirimon --profile work
```

## Keyboard Reference Card

```
TAB         Cycle monitors       r     Resolution
SHIFT+TAB   Prev monitor        s     Scale
↑/k         Move up             t     Transform
↓/j         Move down           v     VRR toggle
←/h         Move left           SPACE Enable/Disable
→/l         Move right          g     Grid size
SHIFT+↑↓←→  Move 10 units       m     Snap mode
             
p           Save profile        a     Apply & Save
o           Load profile        z     Revert staged
d           Delete profile      f5    Refresh
                                ?     Help
                                q     Quit
```

## Performance Tips

- Grid size 8 is good for balance between speed and precision
- Snap mode "Grid" is fastest for alignment
- Don't use too many profiles (they're stored in JSON files)
- Refresh (F5) if outputs seem stale

## Next Steps

- Explore different grid sizes and snap modes
- Create multiple profiles for different setups
- Bind profile commands to keyboard shortcuts in Niri config
- Share your favorite profiles with other Niri users!

Happy monitoring! 🖥️
