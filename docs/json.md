# JSON output

`flow` exposes two machine-readable modes. Both emit exactly the same
schema, and the schema is stable: field names, types, and units do not
change within a major version. Fields may be added; existing fields are
never removed or repurposed.

- `--once --json`: one object on stdout, then exit.
- `--json-stream`: one object per line (JSON Lines), continuously, until
  interrupted.

## Example

```json
{
  "status": "ok",
  "timestamp": "2026-12-11T12:00:00Z",
  "interface": "wlan0",
  "download_bps": 2410000,
  "upload_bps": 195000,
  "download_bytes_per_second": 2410000,
  "upload_bytes_per_second": 195000,
  "download_human": "2.3 MB/s",
  "upload_human": "190 KB/s",
  "peak_down_bps": 2410000,
  "peak_up_bps": 1250000,
  "unit_display": "MB/s"
}
```

A real `--json-stream` line looks like this (numbers are floats):

```jsonl
{"status":"ok","timestamp":"2026-12-08T10:19:17.202252604Z","interface":"wlan0","download_bps":87359.56,"upload_bps":1641711.83,"download_bytes_per_second":87359.56,"upload_bytes_per_second":1641711.83,"download_human":"85 KB/s","upload_human":"1.6 MB/s","peak_down_bps":135358.55,"peak_up_bps":3283404.99,"unit_display":"MB/s"}
```

## Contract

| field | type | units | notes |
| ----- | ---- | ----- | ----- |
| `status` | string | | always `"ok"` on success |
| `timestamp` | string | RFC 3339Nano, UTC (`Z` suffix) | when the sample was taken |
| `interface` | string | | interface the rates were read from |
| `download_bps` | number | bytes per second | deprecated alias, see below |
| `upload_bps` | number | bytes per second | deprecated alias, see below |
| `download_bytes_per_second` | number | bytes per second | preferred name; identical value to `download_bps` |
| `upload_bytes_per_second` | number | bytes per second | preferred name; identical value to `upload_bps` |
| `download_human` | string | | preformatted rate, with `--bits` applied |
| `upload_human` | string | | preformatted rate, with `--bits` applied |
| `peak_down_bps` | number | bytes per second | highest download rate since this process started |
| `peak_up_bps` | number | bytes per second | highest upload rate since this process started |
| `unit_display` | string | | unit of the larger of the two `*_human` strings (for example `MB/s`, or `Mb/s` with `--bits`) |

Rules worth knowing:

- **Numeric rates are always bytes per second.** With `--bits`,
  `download_bps`/`upload_bps` stay in bytes; only the `*_human` strings
  switch to bit units (`Kb/s`, `Mb/s`, ...). Read the numeric fields if you
  want one unambiguous unit.
- **The `*_bps` names are a misnomer we are stuck with.** They have carried
  bytes per second since v1.0.0, and changing their meaning would break
  every existing consumer, so they stay as deprecated aliases with values
  identical to the plainly named `download_bytes_per_second` /
  `upload_bytes_per_second` (added in v1.1.0). New code should use the
  explicit names. The aliases will not be removed before a hypothetical
  v2.0, and any removal will be announced in the changelog first.
- All twelve fields are always present in every object. Values are never
  negative and never `null`.
- Peaks are per-process. `--once` covers the two startup samples the
  process took (the first establishes the counter baseline, the second
  carries a real delta). `--json-stream` peaks grow monotonically across
  the stream.
- Timestamps are always UTC RFC 3339Nano with a `Z` suffix, never local
  time.

## Errors and exit codes

One-shot modes (`--once --json` included) are all-or-nothing:

- Success: exit `0`, one JSON object on stdout.
- No readable sample within the startup timeout (at least 3 seconds; the
wait grows with `--refresh`):
  exit `1`, nothing on stdout, and a diagnostic on stderr naming the
  interface and listing the available ones.
- Template/flag errors exit `2` (see `--format` in
  [integrations](integrations.md)).

`--json-stream` behaves differently by design:

- Transient read failures are reported on stderr
  (`flow: transient read error: ...`) and the stream continues with the
  next sample. Every stdout line stays one clean JSON object.
- The stream runs until interrupted (for example `ctrl+c` or SIGTERM) or a
  write to stdout fails, in which case it stops with a note on stderr.

Consumers can therefore rely on: `"no output"` never means "empty
document"; every line either parses as the full schema or does not exist.

## Usage

```sh
# current rate, as a number
flow --once --json | jq -r '.download_bytes_per_second'

# bits instead of bytes in the human strings
flow --once --json --bits | jq -r '.download_human'

# a specific interface
flow --once --json --interface wlan0 | jq -r '.interface'

# follow the stream, showing only the interesting fields
flow --json-stream | jq -r '"\(.timestamp) \(.download_bps)"'
```

Sampling cadence follows `--refresh` (default 100ms from config). Slow
consumers do not stall the sampler: samples that cannot be delivered in
time are dropped rather than queued, which keeps streamed timestamps
honest under load.

## Compatibility

Fields are added, never removed or repurposed. A consumer can safely
ignore fields it does not know. `--tiny`, `--format`, and the TUI are
unaffected by the JSON modes. For status bar layouts built from the same
data, see [integrations](integrations.md).
