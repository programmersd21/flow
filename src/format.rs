//! Human-readable throughput & byte formatting.

pub fn format_rate(bytes_per_sec: f64, bits: bool, iec: bool) -> String {
    let (val, base, units): (f64, f64, &[&str]) = if bits {
        let v = bytes_per_sec * 8.0;
        if iec {
            (v, 1024.0, &["b/s", "Kib/s", "Mib/s", "Gib/s", "Tib/s"])
        } else {
            (v, 1000.0, &["b/s", "Kb/s", "Mb/s", "Gb/s", "Tb/s"])
        }
    } else if iec {
        (
            bytes_per_sec,
            1024.0,
            &["B/s", "KiB/s", "MiB/s", "GiB/s", "TiB/s"],
        )
    } else {
        (
            bytes_per_sec,
            1000.0,
            &["B/s", "KB/s", "MB/s", "GB/s", "TB/s"],
        )
    };

    scale_value(val, base, units)
}

pub fn format_bytes(bytes: u64, iec: bool) -> String {
    let val = bytes as f64;
    if iec {
        scale_value(val, 1024.0, &["B", "KiB", "MiB", "GiB", "TiB"])
    } else {
        scale_value(val, 1000.0, &["B", "KB", "MB", "GB", "TB"])
    }
}

fn scale_value(mut val: f64, base: f64, units: &[&str]) -> String {
    if !val.is_finite() || val < 0.0 {
        val = 0.0;
    }
    let mut idx = 0;
    while val >= base && idx + 1 < units.len() {
        val /= base;
        idx += 1;
    }
    if idx == 0 || val >= 100.0 {
        format!("{:.0} {}", val, units[idx])
    } else if val >= 10.0 {
        format!("{:.1} {}", val, units[idx])
    } else {
        format!("{:.2} {}", val, units[idx])
    }
}

pub struct FormatContext<'a> {
    pub down: &'a str,
    pub up: &'a str,
    pub interface: &'a str,
    pub latency: &'a str,
    pub session_rx: &'a str,
    pub session_tx: &'a str,
    pub daily_rx: &'a str,
    pub daily_tx: &'a str,
    pub peak_down: &'a str,
    pub peak_up: &'a str,
}

pub fn render_template(tmpl: &str, ctx: &FormatContext<'_>) -> String {
    tmpl.replace("{{.Down}}", ctx.down)
        .replace("{{.Up}}", ctx.up)
        .replace("{{.Interface}}", ctx.interface)
        .replace("{{.Latency}}", ctx.latency)
        .replace("{{.SessionRx}}", ctx.session_rx)
        .replace("{{.SessionTx}}", ctx.session_tx)
        .replace("{{.DailyRx}}", ctx.daily_rx)
        .replace("{{.DailyTx}}", ctx.daily_tx)
        .replace("{{.PeakDown}}", ctx.peak_down)
        .replace("{{.PeakUp}}", ctx.peak_up)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn rate_formatting() {
        assert_eq!(format_rate(0.0, false, false), "0 B/s");
        assert_eq!(format_rate(1500.0, false, false), "1.50 KB/s");
        assert_eq!(format_rate(1_500_000.0, false, false), "1.50 MB/s");
        assert_eq!(format_rate(125_000.0, true, false), "1.00 Mb/s");
    }

    #[test]
    fn template_rendering() {
        let ctx = FormatContext {
            down: "12.3 MB/s",
            up: "1.20 MB/s",
            interface: "wlan0",
            latency: "14ms",
            session_rx: "1.2 GB",
            session_tx: "300 MB",
            daily_rx: "4.5 GB",
            daily_tx: "900 MB",
            peak_down: "20.0 MB/s",
            peak_up: "3.00 MB/s",
        };
        assert_eq!(
            render_template("↓ {{.Down}} ↑ {{.Up}} [{{.Interface}}]", &ctx),
            "↓ 12.3 MB/s ↑ 1.20 MB/s [wlan0]"
        );
    }
}
