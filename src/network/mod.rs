pub mod diagnostics;
pub mod processes;

use serde::{Deserialize, Serialize};
use std::collections::HashMap;
use std::fs;
use std::time::{Duration, Instant};

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct InterfaceStats {
    pub name: String,
    pub rx_bytes: u64,
    pub tx_bytes: u64,
    pub rx_packets: u64,
    pub tx_packets: u64,
    pub rx_errs: u64,
    pub tx_errs: u64,
    pub is_up: bool,
    pub is_loopback: bool,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
pub enum ConnectivityState {
    Online,
    Degraded,
    Offline,
}

impl ConnectivityState {
    #[allow(dead_code)]
    pub fn label(self) -> &'static str {
        match self {
            Self::Online => "online",
            Self::Degraded => "degraded",
            Self::Offline => "offline",
        }
    }
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Sample {
    pub timestamp_ms: u64,
    pub interface: String,
    pub down_bps: f64,
    pub up_bps: f64,
    pub rx_bytes_total: u64,
    pub tx_bytes_total: u64,
    pub rx_packets_sec: f64,
    pub tx_packets_sec: f64,
}

pub struct Collector {
    selected_interface: String,
    prev_stats: HashMap<String, InterfaceStats>,
    prev_time: Option<Instant>,
    start_time: Instant,
    session_rx: u64,
    session_tx: u64,
}

impl Collector {
    pub fn new(interface: String) -> Self {
        let mut c = Self {
            selected_interface: interface,
            prev_stats: HashMap::new(),
            prev_time: None,
            start_time: Instant::now(),
            session_rx: 0,
            session_tx: 0,
        };
        if let Ok(stats) = read_interfaces() {
            for s in stats {
                c.prev_stats.insert(s.name.clone(), s);
            }
            c.prev_time = Some(Instant::now());
        }
        c
    }

    pub fn set_interface(&mut self, iface: String) {
        self.selected_interface = iface;
    }

    pub fn session_totals(&self) -> (u64, u64) {
        (self.session_rx, self.session_tx)
    }

    pub fn available_interfaces(&self) -> Vec<InterfaceStats> {
        read_interfaces().unwrap_or_default()
    }

    pub fn sample(&mut self) -> Sample {
        let now = Instant::now();
        let elapsed = self
            .prev_time
            .map(|t| now.duration_since(t).as_secs_f64())
            .unwrap_or(0.1)
            .max(0.001);

        let current_list = read_interfaces().unwrap_or_default();
        let active_name = resolve_interface(&self.selected_interface, &current_list);

        let mut down_bps = 0.0;
        let mut up_bps = 0.0;
        let mut rx_total = 0;
        let mut tx_total = 0;
        let mut rx_pps = 0.0;
        let mut tx_pps = 0.0;

        if let Some(cur) = current_list.iter().find(|s| s.name == active_name) {
            rx_total = cur.rx_bytes;
            tx_total = cur.tx_bytes;
            if let Some(prev) = self.prev_stats.get(&active_name) {
                let drx = cur.rx_bytes.saturating_sub(prev.rx_bytes);
                let dtx = cur.tx_bytes.saturating_sub(prev.tx_bytes);
                let drxp = cur.rx_packets.saturating_sub(prev.rx_packets);
                let dtxp = cur.tx_packets.saturating_sub(prev.tx_packets);
                down_bps = drx as f64 / elapsed;
                up_bps = dtx as f64 / elapsed;
                rx_pps = drxp as f64 / elapsed;
                tx_pps = dtxp as f64 / elapsed;
                self.session_rx = self.session_rx.saturating_add(drx);
                self.session_tx = self.session_tx.saturating_add(dtx);
            }
        }

        self.prev_stats.clear();
        for s in current_list {
            self.prev_stats.insert(s.name.clone(), s);
        }
        self.prev_time = Some(now);

        Sample {
            timestamp_ms: now.duration_since(self.start_time).as_millis() as u64,
            interface: active_name,
            down_bps,
            up_bps,
            rx_bytes_total: rx_total,
            tx_bytes_total: tx_total,
            rx_packets_sec: rx_pps,
            tx_packets_sec: tx_pps,
        }
    }
}

fn resolve_interface(requested: &str, list: &[InterfaceStats]) -> String {
    if requested != "auto" && !requested.is_empty() {
        if list.iter().any(|i| i.name == requested) {
            return requested.to_string();
        }
        return requested.to_string();
    }
    // Prefer non-loopback interfaces that are up and have traffic.
    if let Some(best) = list
        .iter()
        .filter(|i| !i.is_loopback && i.is_up)
        .max_by_key(|i| i.rx_bytes + i.tx_bytes)
    {
        return best.name.clone();
    }
    list.iter()
        .find(|i| !i.is_loopback)
        .or_else(|| list.first())
        .map(|i| i.name.clone())
        .unwrap_or_else(|| "lo".to_string())
}

#[cfg(target_os = "linux")]
pub fn read_interfaces() -> anyhow::Result<Vec<InterfaceStats>> {
    let content = fs::read_to_string("/proc/net/dev")?;
    let mut out = Vec::new();
    for line in content.lines().skip(2) {
        let Some((name_part, rest)) = line.split_once(':') else {
            continue;
        };
        let name = name_part.trim().to_string();
        let fields: Vec<u64> = rest
            .split_whitespace()
            .filter_map(|s| s.parse::<u64>().ok())
            .collect();
        if fields.len() < 16 {
            continue;
        }
        let operstate =
            fs::read_to_string(format!("/sys/class/net/{name}/operstate")).unwrap_or_default();
        let is_up = operstate.trim() == "up" || name == "lo";
        let is_loopback = name == "lo";
        out.push(InterfaceStats {
            name,
            rx_bytes: fields[0],
            rx_packets: fields[1],
            rx_errs: fields[2],
            tx_bytes: fields[8],
            tx_packets: fields[9],
            tx_errs: fields[10],
            is_up,
            is_loopback,
        });
    }
    Ok(out)
}

#[cfg(not(target_os = "linux"))]
pub fn read_interfaces() -> anyhow::Result<Vec<InterfaceStats>> {
    Ok(vec![InterfaceStats {
        name: "en0".to_string(),
        rx_bytes: 0,
        tx_bytes: 0,
        rx_packets: 0,
        tx_packets: 0,
        rx_errs: 0,
        tx_errs: 0,
        is_up: true,
        is_loopback: false,
    }])
}

#[allow(dead_code)]
pub fn format_uptime(d: Duration) -> String {
    let secs = d.as_secs();
    let h = secs / 3600;
    let m = (secs % 3600) / 60;
    let s = secs % 60;
    if h > 0 {
        format!("{h}h {m:02}m {s:02}s")
    } else if m > 0 {
        format!("{m}m {s:02}s")
    } else {
        format!("{s}s")
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn collector_samples_without_panic() {
        let mut c = Collector::new("auto".to_string());
        let s = c.sample();
        assert!(!s.interface.is_empty());
        assert!(s.down_bps >= 0.0);
        assert!(s.up_bps >= 0.0);
    }
}
