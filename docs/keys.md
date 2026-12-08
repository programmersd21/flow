# keyboard reference

Every binding in flow, grouped by where it applies. All keys work on the
dashboard unless stated otherwise. Overlays keep keyboard focus: while one
is open, dashboard shortcuts do not fire behind it. `esc` or `q` closes an
overlay and returns to the dashboard. `ctrl+c` quits from every screen,
including overlays. `h` (hide chrome) also works everywhere.

## views

| key | action |
| :-: | ------ |
| `1` | hero view |
| `2` | compact view |
| `3` | mini graph |
| `m` | cycle hero, compact, and mini |
| `?` | open help (closes it again while help is open) |
| `h` | hide or show headers, status rows, and footer hints, for clean screenshots |

## monitor controls

| key | action |
| :-: | ------ |
| `i` | cycle network interface (the list refreshes for hot-plug) |
| `I` | show interface details; `r` reloads while open |
| `n` | processes by open connections; `r` reloads while open |
| `l` | open ports: listening TCP and bound UDP, auto-refresh every 5s (see below) |
| `p` | pause or resume sampling (the display freezes; totals keep accounting) |
| `r` | reset peaks and daily totals. Press twice within 2 seconds to confirm; `esc` cancels a pending reset |
| `+` / `-` | faster / slower sampling refresh (also `=` / `_` and keypad `kp+` / `kp-`) |
| `w` | cycle graph time window: 1m, 5m, 15m, 1h, 24h |

## display controls

| key | action |
| :-: | ------ |
| `o` | open the settings menu |
| `d` | cycle display filter: both directions, download only, upload only |
| `t` | open the theme picker |
| `c` | cycle unit scale (auto, KB/s, MB/s, GB/s) |
| `b` | toggle bits/sec and bytes/sec |
| `S` | cycle graph scale: auto, linear, sqrt |
| `G` | toggle the midpoint gridline |
| `s` | export the current frame as `.ansi` and `.txt` snapshots |

## settings menu

`o` opens the settings menu. `j`/`k` (or arrows) move, `enter` or `space`
toggles the selected item, `esc`, `q`, or `o` closes. Every toggle is
written to your config file immediately.

| setting | default | effect |
| ------- | :-----: | ------ |
| big-digit shading | off | graded hero numbers; off keeps them one flat color |
| waveform shading | on | vertical gradient inside the graph |
| live edge | on | soft shading where new samples enter |
| burst ripple | on | traveling highlight on traffic spikes |
| gridlines | on | faint midpoint rule in empty graph space |
| reduced motion | off | disables launch animation, pulses, and ripple |
| bits / bytes | off | unit mode for every readout |
| ping | off | latency probes against the configured target |

## overlays

### common

| key | action |
| :-: | ------ |
| `esc` / `q` | close the overlay (in the theme picker: cancel and revert the preview) |
| `ctrl+c` | quit flow entirely |
| `h` | hide or restore chrome (works inside overlays too) |

### help (`?`)

| key | action |
| :-: | ------ |
| `j` / `k` or arrows | scroll one line |
| `space` / `pgdown` | scroll down five lines |
| `pgup` | scroll up five lines |
| `home` / `end` | jump to the first / last line |
| `esc`, `q`, or `?` | close |

### theme picker (`t`)

| key | action |
| :-: | ------ |
| `j` / `k` or arrows | move and preview the palette live |
| `enter` | apply the theme and save it to config |
| `esc` / `q` | cancel, reverting to the theme you had before opening |

### processes (`n`) and interface details (`I`)

| key | action |
| :-: | ------ |
| `j` / `k` or arrows | scroll |
| `r` | reload (processes keep showing previous rows if the reload fails) |
| `esc` / `q` | close |

### open ports (`l`)

| key | action |
| :-: | ------ |
| `/` | enter filter mode (see below) |
| `s` | cycle sort order: port, process, protocol |
| `r` | refresh now |
| `j` / `k` or arrows | scroll |
| `esc` / `q` / `l` | close |

In filter mode the prompt takes typed text: `backspace` deletes a
character, `esc` or `enter` leaves filter mode (staying in the overlay).
The filter matches case-insensitively against protocol, IP version,
address, port, state, scope, process name, and PID. Multiple
whitespace-separated terms are ANDed, so `tcp nginx` narrows to nginx's
TCP sockets. Ports also refresh automatically every 5 seconds.

## links

Dashboard only. Each opens your default browser:

| key | goes to |
| :-: | ------ |
| `g` | project repository |
| `u` | issue tracker |
| `x` | discussions |
| `$` or `v` | sponsor page |
