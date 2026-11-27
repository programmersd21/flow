use serde::{Deserialize, Serialize};
use std::fs;
use std::path::{Path, PathBuf};
use std::time::Duration;

#[derive(Debug, Clone, Serialize, Deserialize)]
#[serde(default)]
pub struct UiConfig {
    pub view: String,
    pub fps: u16,
    pub animations: bool,
    pub launch_animation: bool,
    pub glyphs: String,
    pub gradient: bool,
    pub glow: bool,
    pub mirrored: bool,
    pub iec: bool,
    pub max_width: u16,
}

impl Default for UiConfig {
    fn default() -> Self {
        Self {
            view: "hero".to_string(),
            fps: 60,
            animations: true,
            launch_animation: true,
            glyphs: "auto".to_string(),
            gradient: true,
            glow: true,
            mirrored: true,
            iec: false,
            max_width: 100,
        }
    }
}

#[derive(Debug, Clone, Serialize, Deserialize)]
#[serde(default)]
pub struct GraphConfig {
    pub window: String,
    pub scale: String,
    pub fixed_max: String,
    pub shared_scale: bool,
    pub smoothing: f64,
    pub peak_hold: bool,
    pub gridlines: bool,
    pub floor: String,
}

impl Default for GraphConfig {
    fn default() -> Self {
        Self {
            window: "60s".to_string(),
            scale: "auto".to_string(),
            fixed_max: "100MB/s".to_string(),
            shared_scale: false,
            smoothing: 0.35,
            peak_hold: true,
            gridlines: true,
            floor: "10KB/s".to_string(),
        }
    }
}

#[derive(Debug, Clone, Serialize, Deserialize)]
#[serde(default)]
pub struct LatencyConfig {
    pub targets: Vec<String>,
    pub method: String,
}

impl Default for LatencyConfig {
    fn default() -> Self {
        Self {
            targets: vec!["1.1.1.1".to_string(), "8.8.8.8".to_string()],
            method: "auto".to_string(),
        }
    }
}

#[derive(Debug, Clone, Serialize, Deserialize)]
#[serde(default)]
pub struct StorageConfig {
    pub enabled: bool,
    pub retention_days: u32,
}

impl Default for StorageConfig {
    fn default() -> Self {
        Self {
            enabled: true,
            retention_days: 90,
        }
    }
}

#[derive(Debug, Clone, Serialize, Deserialize, Default)]
#[serde(default)]
pub struct ProcessesConfig {
    pub resolve_dns: bool,
}

#[derive(Debug, Clone, Serialize, Deserialize, Default)]
#[serde(default)]
pub struct GeoIpConfig {
    pub db_path: String,
}

#[derive(Debug, Clone, Serialize, Deserialize, Default)]
#[serde(default)]
pub struct ExportConfig {
    pub dir: String,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
#[serde(default)]
pub struct Config {
    pub refresh: String,
    pub history: usize,
    pub theme: String,
    pub unit: String,
    pub interface: String,
    pub no_color: bool,
    pub bits: bool,
    pub ping_target: String,
    pub no_anim: bool,
    pub view: String,
    pub window_secs: u64,

    pub ui: UiConfig,
    pub graph: GraphConfig,
    pub latency: LatencyConfig,
    pub storage: StorageConfig,
    pub processes: ProcessesConfig,
    pub geoip: GeoIpConfig,
    pub export: ExportConfig,

    #[serde(skip)]
    pub path: Option<PathBuf>,
    #[serde(skip)]
    pub warnings: Vec<String>,
}

impl Default for Config {
    fn default() -> Self {
        Self {
            refresh: "100ms".to_string(),
            history: 60,
            theme: "default".to_string(),
            unit: "auto".to_string(),
            interface: "auto".to_string(),
            no_color: false,
            bits: false,
            ping_target: "1.1.1.1".to_string(),
            no_anim: false,
            view: "hero".to_string(),
            window_secs: 60,
            ui: UiConfig::default(),
            graph: GraphConfig::default(),
            latency: LatencyConfig::default(),
            storage: StorageConfig::default(),
            processes: ProcessesConfig::default(),
            geoip: GeoIpConfig::default(),
            export: ExportConfig::default(),
            path: None,
            warnings: Vec::new(),
        }
    }
}

impl Config {
    pub fn load() -> Self {
        let mut cfg = Self::default();
        let Ok(path) = config_path() else {
            return cfg;
        };
        cfg.path = Some(path.clone());

        if !path.exists() {
            let _ = cfg.save_to(&path);
            return cfg;
        }

        match fs::read_to_string(&path) {
            Ok(raw) => match toml::from_str::<Config>(&raw) {
                Ok(mut loaded) => {
                    loaded.path = Some(path);
                    loaded.validate();
                    loaded
                }
                Err(e) => {
                    cfg.warnings.push(format!("failed to parse config: {e}"));
                    cfg
                }
            },
            Err(e) => {
                cfg.warnings.push(format!("failed to read config: {e}"));
                cfg
            }
        }
    }

    pub fn save(&self) -> anyhow::Result<()> {
        if let Some(ref p) = self.path {
            self.save_to(p)
        } else {
            let p = config_path()?;
            self.save_to(&p)
        }
    }

    pub fn save_to(&self, path: &Path) -> anyhow::Result<()> {
        if let Some(parent) = path.parent() {
            fs::create_dir_all(parent)?;
        }
        let content = toml::to_string_pretty(self)?;
        fs::write(path, content)?;
        Ok(())
    }

    pub fn validate(&mut self) {
        if self.ui.fps == 0 || self.ui.fps > 120 {
            self.warnings
                .push(format!("ui.fps {} clamped to [1, 120]", self.ui.fps));
            self.ui.fps = self.ui.fps.clamp(1, 120);
        }
        if !(0.0..=1.0).contains(&self.graph.smoothing) {
            self.warnings.push(format!(
                "graph.smoothing {} clamped to [0.0, 1.0]",
                self.graph.smoothing
            ));
            self.graph.smoothing = self.graph.smoothing.clamp(0.0, 1.0);
        }
        if std::env::var("NO_COLOR").is_ok() {
            self.no_color = true;
        }
        if std::env::var("FLOW_REDUCE_MOTION").as_deref() == Ok("1") {
            self.no_anim = true;
            self.ui.animations = false;
        }
    }

    pub fn refresh_duration(&self) -> Duration {
        parse_duration(&self.refresh)
            .unwrap_or_else(|| Duration::from_millis(100))
            .clamp(Duration::from_millis(50), Duration::from_secs(10))
    }

    pub fn animations_enabled(&self) -> bool {
        !self.no_anim && self.ui.animations
    }
}

pub fn parse_duration(s: &str) -> Option<Duration> {
    let s = s.trim();
    if let Some(ms) = s.strip_suffix("ms") {
        ms.trim().parse::<u64>().ok().map(Duration::from_millis)
    } else if let Some(sec) = s.strip_suffix('s') {
        sec.trim().parse::<u64>().ok().map(Duration::from_secs)
    } else if let Some(min) = s.strip_suffix('m') {
        min.trim()
            .parse::<u64>()
            .ok()
            .map(|m| Duration::from_secs(m * 60))
    } else if let Some(hr) = s.strip_suffix('h') {
        hr.trim()
            .parse::<u64>()
            .ok()
            .map(|h| Duration::from_secs(h * 3600))
    } else {
        s.parse::<u64>().ok().map(Duration::from_millis)
    }
}

pub fn config_path() -> anyhow::Result<PathBuf> {
    if let Ok(p) = std::env::var("FLOW_CONFIG")
        && !p.is_empty()
    {
        return Ok(PathBuf::from(p));
    }
    let base =
        dirs::config_dir().ok_or_else(|| anyhow::anyhow!("cannot determine config directory"))?;
    Ok(base.join("flow").join("config.toml"))
}

pub fn data_dir() -> anyhow::Result<PathBuf> {
    if let Ok(p) = std::env::var("FLOW_DATA")
        && !p.is_empty()
    {
        return Ok(PathBuf::from(p));
    }
    let base = dirs::data_local_dir()
        .or_else(dirs::config_dir)
        .ok_or_else(|| anyhow::anyhow!("cannot determine data directory"))?;
    Ok(base.join("flow"))
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn default_config_is_valid() {
        let mut cfg = Config::default();
        cfg.validate();
        assert_eq!(cfg.refresh_duration(), Duration::from_millis(100));
        assert_eq!(cfg.theme, "default");
    }

    #[test]
    fn parse_duration_variants() {
        assert_eq!(parse_duration("100ms"), Some(Duration::from_millis(100)));
        assert_eq!(parse_duration("2s"), Some(Duration::from_secs(2)));
        assert_eq!(parse_duration("5m"), Some(Duration::from_secs(300)));
        assert_eq!(parse_duration("1h"), Some(Duration::from_secs(3600)));
    }
}
