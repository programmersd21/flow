# keyboard reference

all keys work on the dashboard unless stated otherwise. overlays keep focus;
use `esc` or `q` to return. `ctrl+c` quits from every screen.

## views

| key | action |
| :-: | ------ |
| `1` | hero view |
| `2` | compact view |
| `3` | mini graph |
| `m` | cycle hero, compact, and mini |
| `?` | open or close help |
| `h` | hide or show headers, status rows, and footer hints for a clean view |

## monitor

| key | action |
| :-: | ------ |
| `i` | cycle network interface (list refreshes on hot-plug) |
| `I` | show interface details; `r` reloads |
| `n` | open network processes; `r` reloads |
| `l` | open ports (listening tcp & bound udp, auto-refreshes every 5s; `/` filter with ANDed terms, `s` sort, `r` refresh) |
| `p` | pause or resume sampling |
| `r` | reset peaks and daily totals; press twice to confirm |
| `+` / `-` | increase or decrease sampling interval |
| `w` | cycle graph window: 1m, 5m, 15m, 1h, 24h |

## display

| key | action |
| :-: | ------ |
| `h` | hide or show screen chrome |
| `o` | open the settings menu |
| `d` | cycle both, download, and upload display filters |
| `t` | open theme picker; `j` / `k` preview, `enter` applies |
| `c` | cycle unit scale |
| `b` | toggle bits and bytes per second |
| `S` | cycle auto, linear, and square-root graph scaling |
| `G` | toggle midpoint gridline |
| `s` | export `.ansi` and `.txt` snapshots |

## settings menu

`o` opens a keyboard-driven menu. `j` / `k` move, `enter` or `space` toggles,
`esc` closes. Changes are written to your config file immediately.

| setting | default | effect |
| ------- | :-----: | ------ |
| big-digit shading | off | graded hero numbers; off keeps them flat and clean |
| waveform shading | on | vertical gradient inside the graph |
| live edge | on | soft shading where new samples enter |
| burst ripple | on | traveling highlight on traffic spikes |
| gridlines | off | faint scale rule in empty graph space |
| reduced motion | off | disables launch, pulse and ripple |
| bits / bytes | off | unit mode for every readout |

## overlays and links

| key | action |
| :-: | ------ |
| `esc` / `q` | close a menu or cancel theme preview |
| `j` / `k` | move in the theme picker or scroll help, processes and interface details |
| `space` | scroll help down |
| `home` / `end` | jump to the start or end of help |
| `pgup` / `pgdown` | page through help |
| `g` | open the project repository |
| `u` | open issues |
| `x` | open discussions |
| `$` / `v` | open sponsorship page |

`q` quits from the dashboard. `ctrl+c` quits from both the dashboard and
overlays.
