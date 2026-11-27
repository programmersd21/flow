use crate::config::data_dir;
use crate::network::Sample;
use chrono::Local;
use serde::{Deserialize, Serialize};
use std::collections::{BTreeMap, VecDeque};
use std::fs;
use std::path::PathBuf;

#[derive(Debug, Clone, Serialize, Deserialize, Default)]
pub struct DailyTotals {
    pub rx_bytes: u64,
    pub tx_bytes: u64,
}

#[derive(Debug, Clone, Serialize, Deserialize, Default)]
pub struct PersistentStore {
    pub days: BTreeMap<String, DailyTotals>,
}

impl PersistentStore {
    pub fn load() -> Self {
        let Ok(path) = store_path() else {
            return Self::default();
        };
        let Ok(raw) = fs::read_to_string(path) else {
            return Self::default();
        };
        serde_json::from_str(&raw).unwrap_or_default()
    }

    pub fn save(&self) -> anyhow::Result<()> {
        let path = store_path()?;
        if let Some(parent) = path.parent() {
            fs::create_dir_all(parent)?;
        }
        let content = serde_json::to_string_pretty(self)?;
        fs::write(path, content)?;
        Ok(())
    }

    pub fn add_today(&mut self, rx: u64, tx: u64) {
        let today = Local::now().format("%Y-%m-%d").to_string();
        let entry = self.days.entry(today).or_default();
        entry.rx_bytes = entry.rx_bytes.saturating_add(rx);
        entry.tx_bytes = entry.tx_bytes.saturating_add(tx);
    }

    pub fn today(&self) -> DailyTotals {
        let today = Local::now().format("%Y-%m-%d").to_string();
        self.days.get(&today).cloned().unwrap_or_default()
    }

    pub fn reset() -> anyhow::Result<()> {
        let path = store_path()?;
        if path.exists() {
            fs::remove_file(path)?;
        }
        Ok(())
    }
}

fn store_path() -> anyhow::Result<PathBuf> {
    Ok(data_dir()?.join("history.json"))
}

#[derive(Debug, Clone)]
pub struct HistoryRing {
    samples: VecDeque<Sample>,
    capacity: usize,
}

impl HistoryRing {
    pub fn new(capacity: usize) -> Self {
        Self {
            samples: VecDeque::with_capacity(capacity),
            capacity: capacity.max(60),
        }
    }

    pub fn push(&mut self, sample: Sample) {
        if self.samples.len() >= self.capacity {
            self.samples.pop_front();
        }
        self.samples.push_back(sample);
    }

    #[allow(dead_code)]
    pub fn samples(&self) -> &VecDeque<Sample> {
        &self.samples
    }

    pub fn down_series(&self, count: usize) -> Vec<f64> {
        let skip = self.samples.len().saturating_sub(count);
        self.samples.iter().skip(skip).map(|s| s.down_bps).collect()
    }

    pub fn up_series(&self, count: usize) -> Vec<f64> {
        let skip = self.samples.len().saturating_sub(count);
        self.samples.iter().skip(skip).map(|s| s.up_bps).collect()
    }
}
