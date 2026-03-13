# Nirimon - Niri Monitor Manager

A terminal-based monitor and display configuration tool for the **Niri Window Manager**. Nirimon provides an interactive TUI for managing monitor positioning, resolution, scaling, rotation, and other display settings through a visual desk map interface.

> **Note**: Nirimon configures monitors through Niri's KDL configuration files and applies live changes via `niri msg output`. Changes are **staged** — nothing is written until you press `a` to apply and save. See [KDL_CONFIG_IMPLEMENTATION.md](./KDL_CONFIG_IMPLEMENTATION.md) for technical details.

## Features

- 🖥️ **Visual Monitor Layout**: See all connected monitors arranged in a visual desk map
- 📍 **Repositioning**: Move monitors around using keyboard or mouse with smart snapping
- ⚙️ **Resolution Control**: Select from available display modes (resolution × refresh rate)
- 🔍 **Scaling/DPI**: Adjust per-monitor scaling from 0.5x to 3.0x
- 🔄 **Rotation**: Rotate displays (Normal, 90°, 180°, 270°, flipped variants)
- ✨ **VRR Support**: Toggle Variable Refresh Rate (adaptive sync)
- 💾 **Profiles**: Save and restore monitor layout configurations
- 🎯 **Smart Snapping**: Align monitors to edges, centers, or grid
- 🖱️ **Mouse Support**: Click to select, drag to move, scroll to scale
- ⌨️ **Vim Keybindings**: hjkl navigation support

## Installation

### Prerequisites
- Niri window manager installed and running
- Go 1.20 or later

### Build from Source

```bash
git clone https://github.com/rickycbanks/nirimon.git
cd nirimon
go build -o nirimon .
sudo install -Dm755 nirimon /usr/local/bin/nirimon
```

### Using Package Managers

*(Coming soon: Arch AUR, Homebrew, etc.)*

## Usage

### Launch Interactive TUI

```bash
nirimon
```

This opens the interactive monitor configuration interface.

### Apply a Saved Profile

```bash
nirimon --profile home
nirimon --profile work
```

### List Available Profiles

```bash
nirimon --list-profiles
```

Output (JSON format):
```json
["home", "work", "presentation"]
```

### View Current Monitor Layout

```bash
nirimon --active-profile
```

Shows the current monitor positions, scales, modes, and transforms in JSON format.

### Show Help

```bash
nirimon help
```

### Version

```bash
nirimon --version
```

## Keyboard Controls

### Navigation

| Key | Action |
|-----|--------|
| `Tab` | Cycle to next output |
| `Shift+Tab` | Cycle to previous output |
| `↑` / `k` | Move monitor up by 1 grid unit |
| `↓` / `j` | Move monitor down by 1 grid unit |
| `←` / `h` | Move monitor left by 1 grid unit |
| `→` / `l` | Move monitor right by 1 grid unit |
| `Shift+↑` | Move monitor up by 10 grid units |
| `Shift+↓` | Move monitor down by 10 grid units |
| `Shift+←` | Move monitor left by 10 grid units |
| `Shift+→` | Move monitor right by 10 grid units |

### Configuration

| Key | Action |
|-----|--------|
| `r` | Open resolution/refresh rate selector |
| `s` | Open scale/DPI adjuster |
| `t` | Open rotation/transform selector |
| `v` | Toggle VRR (Variable Refresh Rate) |
| `Space` | Enable/disable selected output |
| `g` | Cycle grid size (1, 8, 16, 32, 64 px) |
| `m` | Cycle snap mode (None, Edges, Centers, Grid) |

### Profiles

| Key | Action |
|-----|--------|
| `p` | Save current layout as a new profile |
| `o` | Load and apply a saved profile |
| `d` | Delete a profile |

### Other

| Key | Action |
|-----|--------|
| `a` | Apply & save all staged changes (writes KDL + live `niri msg`) |
| `z` | Revert all staged changes (in-memory only, no disk writes) |
| `f5` | Refresh output status from Niri |
| `?` | Show help message |
| `q` / `Ctrl+C` | Quit (warns if there are unsaved staged changes) |

## Mouse Controls

| Action | Effect |
|--------|--------|
| Left Click | Select monitor |
| Left Drag | Move monitor (with snapping) |
| Right Click | Toggle monitor on/off |
| Scroll Up | Increase scale |
| Scroll Down | Decrease scale |

## Configuration

Configuration files are stored in `~/.config/nirimon/`:

```
~/.config/nirimon/
├── profiles/
│   ├── home.json
│   ├── work.json
│   └── presentation.json
└── config.toml (planned)
```

### Profile Format

Profiles are stored as JSON with the following structure:

```json
{
  "name": "home",
  "timestamp": 1710263400,
  "outputs": {
    "HDMI-1": {
      "x": 0,
      "y": 0,
      "scale": 1.0,
      "transform": 0,
      "mode": {
        "width": 1920,
        "height": 1080,
        "refresh_rate": 60000
      },
      "vrr_enabled": false,
      "active": true
    },
    "DP-1": {
      "x": 1920,
      "y": 0,
      "scale": 1.25,
      "transform": 0,
      "mode": {
        "width": 2560,
        "height": 1440,
        "refresh_rate": 144000
      },
      "vrr_enabled": true,
      "active": true
    }
  }
}
```

## Examples

### Example 1: Basic Setup

```bash
# Launch nirimon
nirimon

# 1. Press Tab to cycle through monitors
# 2. Use arrow keys to position monitors side-by-side
# 3. Press r to select resolution for each monitor
# 4. Press s to adjust scaling if needed
# 5. Press a to apply and save all changes
# 6. Press p to save as a named profile
# 7. Press q to quit
```

### Example 2: Quick Profile Application

```bash
# Save your current setup
nirimon --active-profile > current-layout.json

# Later, apply a saved profile instantly
nirimon --profile home
```

### Example 3: Checking Available Modes

```bash
# Get current layout with all available modes
nirimon --active-profile | jq '.outputs.HDMI-1'
```

## Troubleshooting

### "NIRI_SOCKET environment variable not set"

Make sure you're running nirimon under Niri and that `NIRI_SOCKET` is properly set. This should be automatic when running in a Niri session.

```bash
# Check if Niri is running
echo $NIRI_SOCKET

# If empty, ensure you're in a Niri session
# Add to ~/.bashrc or ~/.zshrc to verify:
env | grep -i niri
```

### Monitor not responding to changes

- Ensure the monitor is currently enabled (press Space to toggle)
- Try pressing F5 to refresh output status from Niri
- Remember: all edits are **staged** — press `a` to apply and write to disk

### Profile not loading

```bash
# List available profiles
nirimon --list-profiles

# Check profile format
cat ~/.config/nirimon/profiles/myprofile.json
```

## Architecture

Nirimon is built with a clean layered architecture:

```
┌─────────────────────────────────────┐
│  TUI (Bubble Tea)                   │
│  ├─ Input Handling (input.go)       │
│  ├─ Rendering (view.go)             │
│  └─ State Management                │
├─────────────────────────────────────┤
│  Business Logic                     │
│  ├─ Monitor Updates (update.go)     │
│  ├─ Snapping Logic                  │
│  └─ Profile Management (profiles.go)│
├─────────────────────────────────────┤
│  Config Layer                       │
│  ├─ KDL Read/Write (kdl_config.go)  │
│  ├─ Live Apply (niri msg output)    │
│  └─ Backup / Restore                │
├─────────────────────────────────────┤
│  Niri IPC Layer (niri_ipc.go)       │
│  ├─ Read-only socket queries        │
│  └─ JSON unmarshaling               │
├─────────────────────────────────────┤
│  System Layer                       │
│  ├─ Configuration (config.go)       │
│  ├─ File I/O                        │
│  └─ Environment Variables           │
└─────────────────────────────────────┘
```

### Core Modules

- **models.go**: Data structures (Output, Mode, Layout, Profile, etc.)
- **niri_ipc.go**: Niri IPC socket communication (read-only queries)
- **kdl_config.go**: KDL config file parsing, writing, and live `niri msg` apply
- **update.go**: State updates, snapping, monitor repositioning; staged-change logic
- **view.go**: TUI rendering with lipgloss
- **input.go**: Input handling and Bubble Tea model; staged/apply/revert workflow
- **profiles.go**: Profile management (save/load/apply)
- **config.go**: Configuration and file system management
- **main.go**: CLI entry point and command handling

## Development

### Building

```bash
go build -o nirimon .
```

### Running Tests

```bash
go test ./...
```

### Code Organization

```
.
├── main.go              # CLI entry point
├── models.go            # Data structures
├── niri_ipc.go          # Niri IPC (read-only)
├── kdl_config.go        # KDL read/write + niri msg apply
├── update.go            # Business logic
├── view.go              # UI rendering
├── input.go             # Input handling
├── profiles.go          # Profile management
├── config.go            # Configuration
├── go.mod               # Dependencies
└── README.md            # This file
```

## Future Roadmap

- [ ] Monitor mirroring support (requires Niri IPC enhancement)
- [ ] Color mode/HDR configuration
- [ ] Monitor naming and aliasing
- [ ] Automatic profile detection based on connected monitors
- [ ] Per-workspace monitor preferences
- [ ] Mouse gesture support
- [ ] Configuration file for persistent preferences
- [ ] Additional language support in help text
- [ ] Package manager support (AUR, Homebrew, etc.)

## Known Limitations

1. **Mirroring**: Not currently exposed in Niri's KDL/IPC protocol
2. **Color Modes**: Limited support for advanced color configuration
3. **EDID Parsing**: Hardware identification is currently name-based
4. **Undo History**: `z` reverts all staged changes at once; per-step undo is not supported

## Contributing

Contributions are welcome! Please feel free to submit issues or pull requests.

## License

MIT License - See LICENSE file for details

## Inspiration

Nirimon is inspired by [hyprmon](https://github.com/erans/hyprmon) by Eran Sandler, adapted specifically for the Niri Window Manager with its own IPC interface and display model.

## Support

For issues, questions, or suggestions:
- 📝 Open an issue on GitHub
- 💬 Check existing documentation
- 🐛 Report bugs with reproduction steps

## Acknowledgments

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - TUI framework
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) - Terminal styling
- [Niri](https://github.com/YaLTeR/niri) - Niri Window Manager
- [Hyprmon](https://github.com/erans/hyprmon) - Original inspiration
