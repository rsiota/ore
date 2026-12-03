# Recorded with: vhs docs/demo.tape
# Requires the `ore` binary at the repo root (make build).

Output docs/demo.gif

# Keep the recording reproducible: no restored session or custom theme.
Env HOME "/tmp/ore-demo-home"
Env XDG_CONFIG_HOME "/tmp/ore-demo-home/.config"

Set FontSize 15
Set Width 1200
Set Height 700
Set Padding 12
Set Margin 0
Set Theme "Catppuccin Latte"

Hide
Type "./ore"
Enter
Show
Sleep 2s

# Browse commits.
Type "j"
Sleep 250ms
Type "j"
Sleep 250ms
Type "j"
Sleep 700ms

# Open the selected commit's files, then blame one.
Type "Enter"
Sleep 900ms
Type "j"
Sleep 300ms
Type "j"
Sleep 500ms

Type "b"
Sleep 1500ms

# Walk blame lines.
Type "j"
Sleep 200ms
Type "j"
Sleep 200ms
Type "j"
Sleep 200ms
Type "j"
Sleep 200ms
Type "j"
Sleep 200ms
Type "j"
Sleep 900ms

# Relationship explorer.
Type "g"
Sleep 150ms
Type "r"
Sleep 1500ms
Type "j"
Sleep 200ms
Type "j"
Sleep 200ms
Type "j"
Sleep 1800ms

# Help overlay, then out.
Type "Escape"
Sleep 400ms
Type "?"
Sleep 1800ms
Type "Escape"
Sleep 400ms
Type "q"
Sleep 500ms
