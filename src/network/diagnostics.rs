use std::collections::VecDeque;
use std::net::{SocketAddr, TcpStream, ToSocketAddrs};
use std::time::{Duration, Instant};

#[derive(Debug, Clone)]
pub struct TargetStats {
    pub target: String,
    pub probe_method: &'static str,
    pub reachable: bool,
    pub last_ms: Option<f64>,
    pub min_ms: Option<f64>,
    pub avg_ms: Option<f64>,
    pub max_ms: Option<f64>,
    pub jitter_ms: Option<f64>,
    pub sent: u64,
    pub failed: u64,
    pub recent: VecDeque<Option<f64>>,
}

impl TargetStats {
    pub fn new(target: String) -> Self {
        Self {
            target,
            probe_method: "TCP:443",
            reachable: false,
            last_ms: None,
            min_ms: None,
            avg_ms: None,
            max_ms: None,
            jitter_ms: None,
            sent: 0,
            failed: 0,
            recent: VecDeque::with_capacity(30),
        }
    }

    pub fn failure_rate(&self) -> f64 {
        if self.sent == 0 {
            0.0
        } else {
            (self.failed as f64 / self.sent as f64) * 100.0
        }
    }

    pub fn record(&mut self, rtt: Option<f64>) {
        self.sent += 1;
        if self.recent.len() >= 30 {
            self.recent.pop_front();
        }
        self.recent.push_back(rtt);

        match rtt {
            Some(ms) => {
                self.reachable = true;
                self.last_ms = Some(ms);
                self.min_ms = Some(self.min_ms.map_or(ms, |m| m.min(ms)));
                self.max_ms = Some(self.max_ms.map_or(ms, |m| m.max(ms)));
                let valid: Vec<f64> = self.recent.iter().flatten().copied().collect();
                if !valid.is_empty() {
                    let sum: f64 = valid.iter().sum();
                    self.avg_ms = Some(sum / valid.len() as f64);
                    if valid.len() >= 2 {
                        let mut diffs = 0.0;
                        for w in valid.windows(2) {
                            diffs += (w[1] - w[0]).abs();
                        }
                        self.jitter_ms = Some(diffs / (valid.len() - 1) as f64);
                    }
                }
            }
            None => {
                self.failed += 1;
                self.reachable = false;
                self.last_ms = None;
            }
        }
    }
}

pub fn probe_tcp(target: &str, timeout: Duration) -> Option<f64> {
    let addr_str = if target.contains(':') {
        target.to_string()
    } else {
        format!("{target}:443")
    };
    let addr: SocketAddr = addr_str.to_socket_addrs().ok()?.next()?;
    let start = Instant::now();
    match TcpStream::connect_timeout(&addr, timeout) {
        Ok(_) => Some(start.elapsed().as_secs_f64() * 1000.0),
        Err(_) => None,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn stats_record_calculates_avg_and_jitter() {
        let mut s = TargetStats::new("1.1.1.1".to_string());
        s.record(Some(10.0));
        s.record(Some(20.0));
        assert!(s.reachable);
        assert_eq!(s.min_ms, Some(10.0));
        assert_eq!(s.max_ms, Some(20.0));
        assert_eq!(s.avg_ms, Some(15.0));
        assert_eq!(s.jitter_ms, Some(10.0));
    }
}
