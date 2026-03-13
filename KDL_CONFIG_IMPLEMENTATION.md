# Nirimon KDL Config Implementation

## Overview

This document describes the major architectural change from IPC-based output configuration to KDL file-based configuration in Nirimon.

## The Problem

Niri **does not expose output configuration via IPC**. The Niri IPC socket provides read-only access to output information through the `Outputs` request, but there is **no IPC API for configuring output properties** such as:
- Resolution and refresh rate
- Scale/DPI
- Rotation/Transform
- Position in logical coordinates
- On/Off state

## The Solution: KDL Configuration Files

All monitor configuration in Niri is controlled through KDL configuration files located in `~/.config/niri/`:

### Configuration File Hierarchy
- **Primary config**: `~/.config/niri/config.kdl`
- **Modular configs**: Can include separate files via `import "path/to/file.kdl"`
- **Common example**: Output definitions in `~/.config/niri/cfg/displays.kdl` (user can configure)

### Output Configuration Format

```kdl
output "eDP-1" {
    mode "1920x1080@120.030"
    scale 2.0
    transform "normal"
    position x=1280 y=0
}

output "HDMI-A-1" {
    off
}
```

### Properties
- **mode**: Resolution and refresh rate (e.g., "1920x1080@120.030")
- **scale**: DPI scaling factor (floating-point, currently integer-only in Niri)
- **transform**: Rotation - "normal", "90", "180", "270", "flipped", "flipped-90", "flipped-180", "flipped-270"
- **position**: Logical coordinates in scaled pixels: `x=<int> y=<int>`
- **off**: Flag to disable an output

## Implementation Details

### New Components

#### kdl_config.go
Handles reading and writing Niri KDL configuration files:

- **KDLManager**: Main manager for config file operations
  - `FindOutputsConfigFile()`: Locates where outputs are configured (main config or imports)
  - `ReadOutputs()`: Parses all output configurations from KDL
  - `WriteOutput()`: Updates/adds an output configuration in KDL
  
- **NiriOutputConfig**: Data structure representing a single output in KDL format
  ```go
  type NiriOutputConfig struct {
      Name      string
      Off       bool
      Mode      string  // e.g., "1920x1080@120.030"
      Scale     float64
      Transform string  // e.g., "normal", "90", "270", "flipped-180"
      PositionX int
      PositionY int
  }
  ```

### Modified Components

#### update.go
All output modification methods now write to KDL config instead of IPC:
- `MoveOutput()`: Updates position in KDL and reloads Niri
- `SetScale()`: Updates scale in KDL and reloads Niri
- `SetMode()`: Updates resolution/refresh rate in KDL and reloads Niri
- `SetTransform()`: Updates rotation in KDL and reloads Niri
- `ToggleActive()`: Toggles "off" flag in KDL and reloads Niri
- `ToggleVRR()`: Currently a no-op (VRR not yet configurable in Niri KDL)

Helper functions:
- `formatModeString(width, height, refreshRate)`: Formats as "WxH@RF.FFF"
- `transformToString(transform)`: Converts Transform enum to KDL string

#### profiles.go
Profile application updated to use KDL config:
- `ApplyProfile()`: Applies all saved output settings to KDL config
- Loops through saved profile and calls `kdlManager.WriteOutput()` for each output
- Calls `ReloadNiriConfig()` once after all outputs are written

#### main.go
- Initializes `KDLManager` from `~/.config/niri/`
- Passes `kdlManager` to `ProfileManager` instead of `ipc`
- Removed IPC-based output action methods

#### niri_ipc.go
- Removed all `SetOutput*()` methods (SetOutputScale, SetOutputMode, SetOutputTransform, SetOutputPosition, SetOutputActive, SetOutputVRR)
- Removed `sendOutputAction()` helper
- Kept `GetOutputs()` for read-only access to current output state
- Added comment explaining IPC is read-only for output info

### Parsing Strategy

The KDL parser uses regular expressions to find and parse output blocks:

1. **Find output blocks**: `output "name" { ... }`
2. **Extract properties**: Parse each property within the block
3. **Handle updates**: Replace existing block or append new one before imports

```go
// Update finds existing output section and replaces it,
// or adds new output before the first import statement
func updateOutputInKDL(content string, output *NiriOutputConfig) string
```

## Workflow

### User Makes Change in TUI
1. User adjusts scale, position, resolution, etc. in Nirimon TUI
2. Nirimon calls `UpdateState` method (e.g., `SetScale()`)

### Update Applied via KDL
1. `SetScale()` creates a `NiriOutputConfig` with the new value
2. Calls `kdlManager.WriteOutput(cfg)`
3. KDL file is read, parsed, and updated
4. Updated KDL is written back to disk
5. `ReloadNiriConfig()` is called to reload Niri

### Niri Reload
1. Executes `niri --replace` (replaces running Niri with new config)
2. Niri re-reads the modified KDL config
3. Applies new output settings immediately
4. Nirimon's TUI updates reflect the new state

## Important Notes

### VRR Configuration
- VRR (Variable Refresh Rate) is not yet supported in Niri's KDL config
- `ToggleVRR()` is currently a no-op that only updates UI state
- Future Niri versions may add VRR support

### Config File Location Discovery
The KDL manager uses this strategy to find where outputs are configured:

1. Check if `~/.config/niri/config.kdl` contains `output "` definitions
2. If not, look for imports and check imported files
3. Check common locations like `~/.config/niri/cfg/displays.kdl`
4. If no outputs found, use main config as default (new outputs will be added there)

### Reload Side Effects
- `niri --replace` will temporarily restart the Niri compositor
- Windows might briefly flicker
- Workspace/window layouts are preserved
- All workspaces remain intact

### Error Handling
- If config file is not found: Error is returned (must be running Niri)
- If KDL parsing fails: Error is returned (won't corrupt file)
- If config write fails: Error is returned (permission issues, etc.)

## Limitations

1. **Monolithic Updates**: Each setting change triggers a full config reload
   - Future: Could batch multiple changes and apply once
   
2. **No Format Preservation**: Regex-based parsing may not preserve all formatting/comments
   - This is acceptable for tool-generated changes
   
3. **Output Matching**: Outputs are matched by connector name only
   - No EDID-based matching (Niri limitation, not this tool)

## Future Improvements

- Batch config writes to reduce reload frequency
- Implement AST-based KDL parsing for better format preservation
- Add support for new Niri features as they're added to KDL config
- Implement color/HDR configuration when Niri exposes it
