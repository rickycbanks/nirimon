# Changelog

## [0.4.0] - Staged Changes, Apply Workflow & Movement Fixes

### Added
- **Staged change workflow**: all edits (move, scale, mode, transform, toggle) are now held
  in memory and only written to the Niri config when the user explicitly presses `a`
- **`a` key — Apply & Save**: writes all staged changes to `~/.config/niri/config.kdl` and
  sends `niri msg output` commands for immediate live effect
- **`z` key — Revert**: discards all staged in-memory changes and restores the state that
  was loaded when nirimon started (no disk writes)
- **Unsaved-changes indicator**: a status line below the monitor list shows
  `○ No changes`, `○ Unsaved changes`, or `● Saved` at all times
- **Quit guard**: pressing `q` with unsaved staged changes shows a warning; a second `q`
  exits cleanly (the KDL file is untouched so nothing needs to be restored)
- **KDL backup on startup**: the output config file is backed up to
  `~/.config/nirimon/backup.kdl` each time the TUI is launched
- `KDLManager.BackupConfig()` and `KDLManager.RestoreConfig()` helper methods

### Fixed
- **Monitor movement dead zone**: with snap mode set to Grid the position previously
  snapped back to its origin on every keypress (moving by 1 px → snap to 0).
  Movement now advances by at least one full grid unit in grid-snap mode
- **`niri msg output position` syntax**: was passing `"X Y"` as a single argument;
  corrected to `position set X Y` (separate args) as required by the CLI
- **Multiple properties per `niri msg` call**: the tool was building a single command
  with multiple actions (`scale … mode … transform …`) which Niri rejects; each
  property is now applied in its own `niri msg output` invocation
- **`ToggleActive` (Space key)** no longer writes to the KDL config immediately;
  it is now staged like all other changes
- Default snap mode changed from `SnapGrid` to `SnapNone` so single-pixel moves
  are visible out of the box

### Changed
- Header simplified to a plain left-aligned `nirimon` label (removed fixed-width
  decorative border that overflowed narrow terminals)
- Key hints updated: `A: apply+save`, `Z: undo` (replaces the old no-op stubs)

---

## [0.3.0] - UI Improvements

### Added
- Default key hints always visible at the bottom of the normal view
- Dedicated full help view (press `?`)
- Terminal-width responsive layout: status bar and hints wrap on narrow terminals

### Fixed
- Status bar overflow on terminals narrower than 80 columns

---

## [0.2.1] - niri msg Compatibility Fix

### Fixed
- Replaced unsupported `niri --replace` reload with `niri msg output <name> <action>`
- Fixed KDL import/include keyword detection (`include` was not recognised)
- Output config file discovery now correctly resolves modular configs
  (e.g. `~/.config/niri/cfg/display.kdl`)

---

## [0.2.0] - KDL Config Architecture

### Changed
- **Breaking**: output configuration now modifies `~/.config/niri/config.kdl` directly
  instead of attempting non-existent IPC write endpoints
- New `KDLManager` for reading, updating and writing KDL output blocks
- All update methods (`SetScale`, `SetMode`, `SetTransform`, `MoveOutput`, etc.)
  route through KDL instead of IPC

### Added
- `kdl_config.go`: KDL parser/writer with regex-based block handling
- `KDL_CONFIG_IMPLEMENTATION.md`: technical reference for the config approach
- Helper functions `formatModeString()` and `transformToString()`

### Fixed
- Scale, mode, transform and position changes now actually apply (IPC write
  endpoints do not exist in Niri; KDL is the correct path)

---

## [0.1.1] - JSON Response Parsing Fix

### Fixed
- `Outputs` IPC response is a JSON object keyed by name, not an array;
  updated unmarshaling accordingly

### Added
- `niri_test.go`: unit test for IPC response parsing
- `--debug` flag: prints detected outputs and current layout as JSON

---

## [0.1.0] - Initial Release

### Added
- Complete Niri monitor manager TUI using Bubble Tea + Lipgloss
- Monitor detection via Niri IPC (`$NIRI_SOCKET`)
- Visual desk map with proportional monitor boxes
- Keyboard navigation (arrow keys + vim hjkl)
- Mouse support (click to select, drag to move, scroll to scale)
- Resolution/mode picker, scale adjuster, rotation selector
- VRR toggle and output enable/disable
- Smart snapping (edges, centers, grid)
- Profile save/load/apply (`~/.config/nirimon/profiles/`)
- CLI flags: `--profile`, `--list-profiles`, `--active-profile`, `--version`


### ⚠️ Breaking Changes
- **Architectural Redesign**: Output configuration now uses KDL config files instead of IPC
- This is a required change because Niri does **not** expose output configuration via IPC

### Added
- **KDL Configuration Manager** (`kdl_config.go`):
  - Reads and parses Niri KDL config files
  - Automatically finds output config in main config or imported files
  - Updates output settings and writes back to KDL
  - Handles modular configs (e.g., `cfg/displays.kdl`)

- **Config-based Output Updates**:
  - All monitor changes now write to `~/.config/niri/config.kdl`
  - Changes applied via `niri --replace` (config reload)
  - Supports all output properties: position, scale, mode, transform, active state

- **Comprehensive Documentation**:
  - `KDL_CONFIG_IMPLEMENTATION.md`: Technical deep-dive
  - Updated README with architecture note
  - Added changelog (this file)

### Fixed
- ✅ Scale adjustment: "error parsing request" - FIXED (was using non-existent IPC endpoint)
- ✅ Mode changes: Now work via KDL config
- ✅ Transform/rotation: Now work via KDL config
- ✅ Position changes: Now work via KDL config
- ✅ Output enable/disable: Now work via KDL config

### Removed
- Removed all `SetOutput*()` IPC methods (they don't exist in Niri):
  - `SetOutputPosition()`
  - `SetOutputScale()`
  - `SetOutputMode()`
  - `SetOutputTransform()`
  - `SetOutputActive()`
  - `SetOutputVRR()` (VRR not yet configurable in Niri KDL)
  - `sendOutputAction()` helper

### Changed
- **ProfileManager**: Now uses KDLManager instead of IPC for applying profiles
- **UpdateState**: All modifications write to KDL config and trigger reload
- **Helper functions**: New KDL-aware formatters
  - `formatModeString()`: Converts to "WxH@RF" format
  - `transformToString()`: Converts Transform enum to KDL strings

### Technical Details
- Uses regex-based KDL parsing (simple and reliable)
- Config updates preserve existing structure where possible
- New outputs added before import statements in KDL
- Reload strategy: `niri --replace` replaces running compositor with updated config

### Known Limitations
- VRR toggle is UI-only (Niri KDL doesn't support VRR config yet)
- Each change triggers full config reload (future: batch updates)
- Regex parsing may not preserve all formatting (acceptable for tool-generated changes)

### Testing
- Build passes successfully
- No compilation warnings
- Version command works
- ProfileManager integrated with KDLManager

## [0.1.1] - JSON Response Parsing Fix

### Fixed
- Fixed JSON unmarshaling error: "cannot unmarshal object into array"
  - Changed Outputs response parsing from `[]NiriOutput` to `map[string]NiriOutput`
  - Added unit test `TestResponseParsing` to validate JSON parsing

### Added
- Unit tests for IPC response parsing
- Debug utility with `--debug` flag for diagnostics

## [0.1.0] - Initial Release

### Added
- Complete Niri monitor manager TUI
- Monitor detection via Niri IPC
- Visual desk map interface
- Keyboard and mouse controls
- Resolution/mode selection
- Scale adjustment
- Rotation/transform support
- Monitor positioning
- Profile save/load system
- Multiple snap modes (edges, centers, grid)
- Comprehensive documentation
