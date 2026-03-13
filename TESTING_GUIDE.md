# Nirimon Testing Guide

## Binary Location
```bash
/home/ricky/git/nirimon/nirimon
```

## Prerequisite: Running Niri
This tool **must** be run under Niri window manager:
```bash
# Check if Niri is running
echo $NIRI_SOCKET
# Should output: /run/user/1000/niri.sock (or similar path)

# If not set, Niri is not running - start it first
```

## Testing the Binary

### 1. Interactive TUI Mode
```bash
cd /home/ricky/git/nirimon
./nirimon
```

**What to test:**
- ✓ TUI loads without errors
- ✓ Monitor desk map displays all connected monitors
- ✓ Keyboard controls work (arrow keys, hjkl)
- ✓ Grid size adjustment (press `g` to cycle)
- ✓ Snap mode toggle (press `m` to cycle)
- ✓ Monitor selection (Tab, arrow keys or click)

### 2. Staged Apply Workflow (The Main Test)
In the TUI:
1. Select a monitor (Tab or click)
2. **Adjust Scale**: Press `s` and use `+`/`-`
3. **Adjust Position**: Use arrow keys to move monitor in the desk map
4. **Change Resolution**: Press `r` to open mode selector
5. **Rotate**: Press `t` to cycle transform
6. **Check status indicator**: Should show `○ Unsaved changes`
7. **Apply**: Press `a` to apply all staged changes
8. **Check status indicator**: Should show `● Saved`

> Note: changes are **staged** until `a` is pressed.
> `z` reverts all staged changes without touching the config file.

**Success Indicators:**
- ✅ Changes only apply after pressing `a`
- ✅ Physical monitor changes resolution/scaling after `a`
- ✅ Config updates reflected in `~/.config/niri/cfg/display.kdl` (or `config.kdl`)
- ✅ Pressing `z` before `a` restores original state

### 3. Backup & Revert
On launch, nirimon creates a backup of the output config:
```bash
ls ~/.config/nirimon/backup.kdl
```
Quitting without applying (`q` twice if there are unsaved changes) leaves the
KDL file untouched — the backup is there as an additional safety net.

### 4. Profile Management
```bash
# Save current layout
./nirimon   # then press 'p' in TUI

# List saved profiles
./nirimon --list-profiles

# Apply a profile
./nirimon --profile my-setup
```

### 5. Debug Mode
```bash
./nirimon --debug
```
Shows diagnostic information about detected monitors.

### 6. Version Check
```bash
./nirimon --version
# Should output: nirimon v0.4.0
```

## Troubleshooting

### "Not connected to Niri" error
- [ ] Check if Niri is running: `echo $NIRI_SOCKET`
- [ ] Make sure NIRI_SOCKET is set in your environment
- [ ] Restart Niri if needed

### "Config file not found" error
- [ ] Check if `~/.config/niri/config.kdl` exists
- [ ] Niri should create this file on first run
- [ ] Try: `ls -la ~/.config/niri/`

### Monitor changes don't apply after pressing `a`
- [ ] Check Niri output: `niri msg outputs`
- [ ] Verify config was updated: `cat ~/.config/niri/config.kdl`
- [ ] Check `niri msg output <name> --help` for supported actions
- [ ] Check for permission issues: `ls -l ~/.config/niri/`

### Binary won't run
- [ ] Make executable: `chmod +x /home/ricky/git/nirimon/nirimon`
- [ ] Check Go version: `go version` (need 1.20+)
- [ ] Try rebuild: `cd ~/git/nirimon && go build`

## Expected Behavior

### Successful Operation
1. User adjusts monitor settings in TUI (staged, not applied yet)
2. Status indicator shows `○ Unsaved changes`
3. User presses `a`
4. KDL config file is written (~instant)
5. `niri msg output <name> <property>` commands execute per changed property
6. Monitor settings change on screen
7. Status indicator shows `● Saved`
8. TUI remains responsive

### Quitting Without Saving
1. User makes changes but presses `q` instead of `a`
2. Warning shown: "You have unsaved changes — press q again to quit without saving"
3. Second `q` exits; KDL config is untouched (backup exists at `~/.config/nirimon/backup.kdl`)

### UI Responsiveness
- Monitor boxes update in real-time as keys are pressed
- Keyboard input is responsive
- Mouse clicks register immediately
- Grid overlay appears/disappears smoothly

## Known Limitations
- Config parsing is regex-based (may not preserve all KDL comments in output blocks)
- Per-step undo not implemented; `z` reverts all staged changes at once
- Profile apply uses KDL + `niri msg` — same apply path as interactive mode

## Success Criteria
All of the following should work for a successful release:
- [ ] TUI launches without errors
- [ ] Monitor detection works (Outputs query via IPC)
- [ ] Scale adjustment stages, then applies on `a`
- [ ] Mode changes stage, then apply on `a`
- [ ] Position changes stage, then apply on `a`
- [ ] Rotation stages, then applies on `a`
- [ ] Monitor enable/disable stages, then applies on `a`
- [ ] `z` reverts all staged changes cleanly
- [ ] Quit guard warns on unsaved changes
- [ ] Profiles save and load correctly
- [ ] No crash on edge cases
- [ ] Clean error messages for failures

## Reporting Issues

If you encounter issues, please note:
1. **What were you trying to do?** (scale, mode, position, etc.)
2. **What error did you see?** (exact error message)
3. **What is your Niri setup?** (number of monitors, resolution, layout)
4. **Config state**: Output of `grep -A 10 'output "' ~/.config/niri/config.kdl`
5. **Niri version**: Output of `niri --version`

This helps identify whether it's a configuration issue or a bug in nirimon.
