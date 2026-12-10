# flow demo for VHS: `make demo` (needs vhs and ttyd on PATH).
#
# A tour of the whole app, eye candy first: hero view while the waveform
# builds, then every view, overlay, and the CLI one-shots. Config and stats
# are redirected to /tmp inside a Hide block, so the recording shows only
# plain `./bin/flow` and never touches a real config file.
Output assets/demo.gif

Set Shell "bash"
# FontFamily must name a family actually installed on the recording machine:
# an unmatched name silently falls back to a proportional font and garbles
# the whole layout with wide letter-spacing.
Set FontFamily "JetBrainsMono Nerd Font Mono"
Set FontSize 14
Set Width 1240
Set Height 780
Set Framerate 24
Set Padding 24
Set BorderRadius 12
Set WindowBar Colorful
Set WindowBarSize 36
Set CursorBlink false
Set TypingSpeed 40ms
Set Theme "OneHalfDark"

Hide
Type "export FLOW_CONFIG=/tmp/flow-demo.toml FLOW_DATA=/tmp/flow-demo-data; clear"
Enter
Sleep 1s
Show

Type "./bin/flow"
Enter
Sleep 7s

# hero: window, units, bits toasts
Type "w"
Sleep 1.5s
Type "c"
Sleep 1.5s
Type "b"
Sleep 1.5s

# compact, then mini, then back to hero
Type "2"
Sleep 2.5s
Type "3"
Sleep 2.5s
Type "1"
Sleep 1.5s

# theme picker: flick through previews, apply one
Type "t"
Sleep 1s
Type "j"
Sleep 800ms
Type "j"
Sleep 800ms
Type "j"
Sleep 800ms
Enter
Sleep 2s

# help, with a little scrolling
Type "?"
Sleep 1.5s
Type "j"
Sleep 600ms
Type "j"
Sleep 600ms
Type "?"
Sleep 1s

# settings: turn on big-digit shading, then close
Type "o"
Sleep 1.5s
Enter
Sleep 1s
Escape
Sleep 1.5s

# live process list, then open ports (and cycle its sort)
Type "n"
Sleep 2.5s
Escape
Sleep 1s
Type "l"
Sleep 2.5s
Type "s"
Sleep 1.2s
Escape
Sleep 1s

# interface details
Type "I"
Sleep 2s
Escape
Sleep 1s

# pause / resume, display filter, chromeless graph, reset prompt
Type "p"
Sleep 1.2s
Type "p"
Sleep 1s
Type "d"
Sleep 1.2s
Type "d"
Sleep 1s
Type "h"
Sleep 2s
Type "h"
Sleep 1s
Type "r"
Sleep 2s

# back to the shell: the one-shot CLI modes
Type "q"
Sleep 1s
Type "./bin/flow --once"
Enter
Sleep 1.5s
Type "./bin/flow --once --json"
Enter
Sleep 2s
Type "./bin/flow --tiny"
Enter
Sleep 1.5s
Type "./bin/flow --format 'down {{.Down}} up {{.Up}}'"
Enter
Sleep 2s
