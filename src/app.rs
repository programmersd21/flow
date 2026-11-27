use crate::config::{Config, data_dir, parse_duration};
use crate::history::{HistoryRing, PersistentStore};
use crate::network::diagnostics::TargetStats;
use crate::network::processes::{ConnectionInfo, ProcessSort};
use crate::network::{Collector, ConnectivityState, Sample};
use crate::theme::{BUILTIN_THEMES, Theme};
use chrono::Local;
use serde::Serialize;
use std::path::PathBuf;
use std::time::{Duration, Instant};

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum View {
    Overview,
    Processes,
    Diagnostics,
    History,
    Settings,
}

impl View {
    pub fn all() -> &'static [View] {
        &[
            View::Overview,
            View::Processes,
            View::Diagnostics,
            View::History,
            View::Settings,
        ]
    }

    pub fn title(self) -> &'static str {
        match self {
            View::Overview => "overview",
            View::Processes => "processes",
            View::Diagnostics => "diagnostics",
            View::History => "history",
            View::Settings => "settings",
        }
    }

    pub fn index(self) -> usize {
        match self {
            View::Overview => 1,
            View::Processes => 2,
            View::Diagnostics => 3,
            View::History => 4,
            View::Settings => 5,
        }
    }

    #[allow(dead_code)]
    pub fn next(self) -> Self {
        let all = Self::all();
        let i = all.iter().position(|v| *v == self).unwrap_or(0);
        all[(i + 1) % all.len()]
    }

    #[allow(dead_code)]
    pub fn prev(self) -> Self {
        let all = Self::all();
        let i = all.iter().position(|v| *v == self).unwrap_or(0);
        all[(i + all.len() - 1) % all.len()]
    }
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Overlay {
    None,
    Help,
    CommandPalette,
    ThemePicker,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum ScaleMode {
    Auto,
    Linear,
    Sqrt,
}

impl ScaleMode {
    #[allow(dead_code)]
    pub fn next(self) -> Self {
        match self {
            Self::Auto => Self::Linear,
            Self::Linear => Self::Sqrt,
            Self::Sqrt => Self::Auto,
        }
    }

    #[allow(dead_code)]
    pub fn prev(self) -> Self {
        match self {
            Self::Auto => Self::Sqrt,
            Self::Linear => Self::Auto,
            Self::Sqrt => Self::Linear,
        }
    }

    pub fn label(self) -> &'static str {
        match self {
            Self::Auto => "auto",
            Self::Linear => "linear",
            Self::Sqrt => "sqrt",
        }
    }
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum TimeWindow {
    OneMin,
    FiveMin,
    FifteenMin,
    OneHour,
}

impl TimeWindow {
    #[allow(dead_code)]
    pub fn next(self) -> Self {
        match self {
            Self::OneMin => Self::FiveMin,
            Self::FiveMin => Self::FifteenMin,
            Self::FifteenMin => Self::OneHour,
            Self::OneHour => Self::OneMin,
        }
    }

    #[allow(dead_code)]
    pub fn prev(self) -> Self {
        match self {
            Self::OneMin => Self::OneHour,
            Self::FiveMin => Self::OneMin,
            Self::FifteenMin => Self::FiveMin,
            Self::OneHour => Self::FifteenMin,
        }
    }

    pub fn label(self) -> &'static str {
        match self {
            Self::OneMin => "1m",
            Self::FiveMin => "5m",
            Self::FifteenMin => "15m",
            Self::OneHour => "1h",
        }
    }

    #[allow(dead_code)]
    pub fn span_label(self) -> &'static str {
        match self {
            Self::OneMin => "−60s",
            Self::FiveMin => "−5m",
            Self::FifteenMin => "−15m",
            Self::OneHour => "−1h",
        }
    }

    pub fn sample_count(self) -> usize {
        match self {
            Self::OneMin => 120,
            Self::FiveMin => 300,
            Self::FifteenMin => 600,
            Self::OneHour => 1200,
        }
    }
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum CommandId {
    Overview,
    Processes,
    Diagnostics,
    History,
    Settings,
    CycleInterface,
    ToggleBits,
    ToggleIec,
    CycleWindow,
    CycleScale,
    ToggleGrid,
    ToggleAnim,
    ThemePicker,
    ResetPeaks,
    ExportHistory,
    SaveConfig,
    Help,
    Pause,
    Quit,
}

#[allow(dead_code)]
pub struct PaletteItem {
    pub label: &'static str,
    pub hint: &'static str,
    pub id: CommandId,
}

pub const PALETTE: &[PaletteItem] = &[
    PaletteItem {
        label: "Go to overview",
        hint: "1",
        id: CommandId::Overview,
    },
    PaletteItem {
        label: "Go to processes",
        hint: "2",
        id: CommandId::Processes,
    },
    PaletteItem {
        label: "Go to diagnostics",
        hint: "3",
        id: CommandId::Diagnostics,
    },
    PaletteItem {
        label: "Go to history",
        hint: "4",
        id: CommandId::History,
    },
    PaletteItem {
        label: "Go to settings",
        hint: "5",
        id: CommandId::Settings,
    },
    PaletteItem {
        label: "Cycle network interface",
        hint: "i",
        id: CommandId::CycleInterface,
    },
    PaletteItem {
        label: "Toggle bits / bytes",
        hint: "b",
        id: CommandId::ToggleBits,
    },
    PaletteItem {
        label: "Toggle SI / IEC units",
        hint: "u",
        id: CommandId::ToggleIec,
    },
    PaletteItem {
        label: "Cycle time window",
        hint: "w",
        id: CommandId::CycleWindow,
    },
    PaletteItem {
        label: "Cycle graph scale",
        hint: "s",
        id: CommandId::CycleScale,
    },
    PaletteItem {
        label: "Toggle gridlines",
        hint: "g",
        id: CommandId::ToggleGrid,
    },
    PaletteItem {
        label: "Toggle animations",
        hint: "a",
        id: CommandId::ToggleAnim,
    },
    PaletteItem {
        label: "Pick a theme",
        hint: "t",
        id: CommandId::ThemePicker,
    },
    PaletteItem {
        label: "Reset peak counters",
        hint: "r",
        id: CommandId::ResetPeaks,
    },
    PaletteItem {
        label: "Export history as JSON",
        hint: "e",
        id: CommandId::ExportHistory,
    },
    PaletteItem {
        label: "Save configuration",
        hint: "S",
        id: CommandId::SaveConfig,
    },
    PaletteItem {
        label: "Pause / resume sampling",
        hint: "space",
        id: CommandId::Pause,
    },
    PaletteItem {
        label: "Open keyboard help",
        hint: "?",
        id: CommandId::Help,
    },
    PaletteItem {
        label: "Quit flow",
        hint: "q",
        id: CommandId::Quit,
    },
];

pub fn palette_matches(query: &str) -> Vec<&'static PaletteItem> {
    let tokens: Vec<String> = query
        .to_lowercase()
        .split_whitespace()
        .map(str::to_string)
        .collect();
    PALETTE
        .iter()
        .filter(|item| {
            let haystack = format!("{} {}", item.label, item.hint).to_lowercase();
            tokens.iter().all(|t| haystack.contains(t))
        })
        .collect()
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
#[allow(dead_code)]
pub enum SettingsAction {
    Theme,
    Animations,
    Gridlines,
    Units,
    UnitBase,
    Scale,
    Window,
    Interface,
    Refresh,
    Retention,
    Storage,
    ResetPeaks,
    Save,
}

#[allow(dead_code)]
pub struct SettingsItem {
    pub group: &'static str,
    pub label: &'static str,
    pub value: String,
    pub hint: &'static str,
    pub action: SettingsAction,
}

pub struct App {
    pub config: Config,
    pub theme: Theme,
    pub view: View,
    pub overlay: Overlay,
    pub paused: bool,
    pub should_quit: bool,

    pub collector: Collector,
    pub history: HistoryRing,
    pub store: PersistentStore,
    pub latest: Sample,
    pub smoothed_down: f64,
    pub smoothed_up: f64,
    pub vel_down: f64,
    pub vel_up: f64,
    pub peak_down: f64,
    pub peak_up: f64,
    #[allow(dead_code)]
    pub connectivity: ConnectivityState,

    pub scale_mode: ScaleMode,
    pub window: TimeWindow,
    pub gridlines: bool,
    #[allow(dead_code)]
    pub start_time: Instant,

    // Processes view state
    pub connections: Vec<ConnectionInfo>,
    pub proc_filter: String,
    pub proc_searching: bool,
    pub proc_sort: ProcessSort,
    pub proc_selected: usize,

    // Diagnostics view state
    pub targets: Vec<TargetStats>,
    pub diag_selected: usize,

    // History view state
    pub history_selected: usize,

    // Settings view state
    pub settings_selected: usize,

    // Command palette & theme picker
    pub palette_query: String,
    pub palette_selected: usize,
    pub theme_selected: usize,
    pub theme_original: Option<String>,

    // Notification toast
    pub toast: Option<(String, Instant)>,
}

impl App {
    pub fn new(config: Config) -> Self {
        let theme = Theme::by_name(&config.theme, config.no_color);
        let mut collector = Collector::new(config.interface.clone());
        let latest = collector.sample();
        let store = PersistentStore::load();
        let targets = config
            .latency
            .targets
            .iter()
            .cloned()
            .map(TargetStats::new)
            .collect();

        let theme_selected = BUILTIN_THEMES
            .iter()
            .position(|&t| t == config.theme)
            .unwrap_or(0);

        Self {
            config,
            theme,
            view: View::Overview,
            overlay: Overlay::None,
            paused: false,
            should_quit: false,
            collector,
            history: HistoryRing::new(1200),
            store,
            latest,
            smoothed_down: 0.0,
            smoothed_up: 0.0,
            vel_down: 0.0,
            vel_up: 0.0,
            peak_down: 0.0,
            peak_up: 0.0,
            connectivity: ConnectivityState::Online,
            scale_mode: ScaleMode::Auto,
            window: TimeWindow::OneMin,
            gridlines: true,
            start_time: Instant::now(),
            connections: Vec::new(),
            proc_filter: String::new(),
            proc_searching: false,
            proc_sort: ProcessSort::Name,
            proc_selected: 0,
            targets,
            diag_selected: 0,
            history_selected: 0,
            settings_selected: 0,
            palette_query: String::new(),
            palette_selected: 0,
            theme_selected,
            theme_original: None,
            toast: None,
        }
    }

    pub fn notify(&mut self, msg: impl Into<String>) {
        self.toast = Some((msg.into(), Instant::now()));
    }

    pub fn set_view(&mut self, view: View) {
        self.view = view;
        match view {
            View::Processes => self.clamp_proc_selection(),
            View::Diagnostics => self.move_diag(0),
            View::History => self.move_history(0),
            View::Settings => self.move_settings(0),
            View::Overview => {}
        }
    }

    pub fn on_sample(&mut self, sample: Sample) {
        if self.paused {
            return;
        }
        if !self.config.animations_enabled() {
            self.smoothed_down = sample.down_bps;
            self.smoothed_up = sample.up_bps;
        }
        self.peak_down = self.peak_down.max(sample.down_bps);
        self.peak_up = self.peak_up.max(sample.up_bps);
        self.latest = sample.clone();
        self.history.push(sample);
        self.clamp_proc_selection();
    }

    pub fn tick_animation(&mut self, dt: f64) {
        if let Some((_, ts)) = self.toast
            && ts.elapsed() > Duration::from_millis(2600)
        {
            self.toast = None;
        }
        if self.paused || !self.config.animations_enabled() {
            return;
        }
        self.smoothed_down = crate::animate::spring(
            self.smoothed_down,
            self.latest.down_bps,
            &mut self.vel_down,
            dt,
        );
        self.smoothed_up =
            crate::animate::spring(self.smoothed_up, self.latest.up_bps, &mut self.vel_up, dt);
    }

    pub fn cycle_interface(&mut self) {
        let ifaces = self.collector.available_interfaces();
        if ifaces.is_empty() {
            return;
        }
        let cur = self.latest.interface.clone();
        let idx = ifaces.iter().position(|i| i.name == cur).unwrap_or(0);
        let next = &ifaces[(idx + 1) % ifaces.len()];
        self.collector.set_interface(next.name.clone());
        self.notify(format!("Interface: {}", next.name));
    }

    #[allow(dead_code)]
    pub fn set_theme(&mut self, name: &str) {
        self.config.theme = name.to_string();
        self.theme = Theme::by_name(name, self.config.no_color);
        self.notify(format!("Theme: {name}"));
    }

    pub fn open_theme_picker(&mut self) {
        self.theme_selected = BUILTIN_THEMES
            .iter()
            .position(|&t| t == self.config.theme)
            .unwrap_or(0);
        self.theme_original = Some(self.config.theme.clone());
        self.overlay = Overlay::ThemePicker;
    }

    pub fn preview_theme(&mut self, index: usize) {
        if let Some(&name) = BUILTIN_THEMES.get(index) {
            self.theme_selected = index;
            self.config.theme = name.to_string();
            self.theme = Theme::by_name(name, self.config.no_color);
        }
    }

    pub fn confirm_theme(&mut self) {
        let name = self.config.theme.clone();
        self.theme_original = None;
        self.overlay = Overlay::None;
        self.notify(format!("Theme: {name}"));
    }

    pub fn cancel_theme(&mut self) {
        if let Some(name) = self.theme_original.take() {
            self.config.theme = name.clone();
            self.theme = Theme::by_name(&name, self.config.no_color);
        }
        self.overlay = Overlay::None;
    }

    pub fn reset_peaks(&mut self) {
        self.peak_down = 0.0;
        self.peak_up = 0.0;
        self.notify("Peak counters reset");
    }

    pub fn toggle_animations(&mut self) {
        let enabled = !self.config.animations_enabled();
        self.config.no_anim = !enabled;
        self.config.ui.animations = enabled;
        self.notify(if enabled {
            "Animations on"
        } else {
            "Animations off"
        });
    }

    pub fn toggle_iec(&mut self) {
        self.config.ui.iec = !self.config.ui.iec;
        self.notify(if self.config.ui.iec {
            "Units: IEC (1024)"
        } else {
            "Units: SI (1000)"
        });
    }

    pub fn visible_connections(&self) -> Vec<&ConnectionInfo> {
        let filter = self.proc_filter.to_lowercase();
        let mut out: Vec<&ConnectionInfo> = self
            .connections
            .iter()
            .filter(|c| {
                filter.is_empty()
                    || c.process_name.to_lowercase().contains(&filter)
                    || c.local_addr.to_lowercase().contains(&filter)
                    || c.remote_addr.to_lowercase().contains(&filter)
                    || c.state.to_lowercase().contains(&filter)
                    || c.protocol.to_lowercase().contains(&filter)
            })
            .collect();

        out.sort_by(|a, b| match self.proc_sort {
            ProcessSort::Pid => a.pid.unwrap_or(u32::MAX).cmp(&b.pid.unwrap_or(u32::MAX)),
            ProcessSort::Name => a
                .process_name
                .to_lowercase()
                .cmp(&b.process_name.to_lowercase()),
            ProcessSort::Protocol => a.protocol.cmp(&b.protocol),
            ProcessSort::State => a.state.cmp(&b.state),
        });
        out
    }

    pub fn clamp_proc_selection(&mut self) {
        let len = self.visible_connections().len();
        if len == 0 {
            self.proc_selected = 0;
        } else if self.proc_selected >= len {
            self.proc_selected = len - 1;
        }
    }

    pub fn move_proc(&mut self, delta: isize) {
        let len = self.visible_connections().len();
        if len == 0 {
            self.proc_selected = 0;
            return;
        }
        let next = self.proc_selected as isize + delta;
        self.proc_selected = next.clamp(0, len as isize - 1) as usize;
    }

    pub fn move_diag(&mut self, delta: isize) {
        if self.targets.is_empty() {
            self.diag_selected = 0;
            return;
        }
        let next = self.diag_selected as isize + delta;
        self.diag_selected = next.clamp(0, self.targets.len() as isize - 1) as usize;
    }

    pub fn move_history(&mut self, delta: isize) {
        if self.store.days.is_empty() {
            self.history_selected = 0;
            return;
        }
        let next = self.history_selected as isize + delta;
        self.history_selected = next.clamp(0, self.store.days.len() as isize - 1) as usize;
    }

    pub fn settings_items(&self) -> Vec<SettingsItem> {
        vec![
            SettingsItem {
                group: "appearance",
                label: "theme",
                value: self.config.theme.clone(),
                hint: "enter to pick",
                action: SettingsAction::Theme,
            },
            SettingsItem {
                group: "appearance",
                label: "animations",
                value: on_off(self.config.animations_enabled()),
                hint: "enter to toggle",
                action: SettingsAction::Animations,
            },
            SettingsItem {
                group: "appearance",
                label: "gridlines",
                value: on_off(self.gridlines),
                hint: "enter to toggle",
                action: SettingsAction::Gridlines,
            },
            SettingsItem {
                group: "units",
                label: "throughput",
                value: if self.config.bits {
                    "bits/sec".to_string()
                } else {
                    "bytes/sec".to_string()
                },
                hint: "enter to toggle",
                action: SettingsAction::Units,
            },
            SettingsItem {
                group: "units",
                label: "unit base",
                value: if self.config.ui.iec {
                    "IEC · 1024".to_string()
                } else {
                    "SI · 1000".to_string()
                },
                hint: "enter to toggle",
                action: SettingsAction::UnitBase,
            },
            SettingsItem {
                group: "units",
                label: "graph scale",
                value: self.scale_mode.label().to_string(),
                hint: "←/→ to cycle",
                action: SettingsAction::Scale,
            },
            SettingsItem {
                group: "units",
                label: "time window",
                value: self.window.label().to_string(),
                hint: "←/→ to cycle",
                action: SettingsAction::Window,
            },
            SettingsItem {
                group: "network",
                label: "interface",
                value: self.latest.interface.clone(),
                hint: "enter to cycle",
                action: SettingsAction::Interface,
            },
            SettingsItem {
                group: "network",
                label: "sample rate",
                value: self.config.refresh.clone(),
                hint: "←/→ to adjust",
                action: SettingsAction::Refresh,
            },
            SettingsItem {
                group: "storage",
                label: "keep history",
                value: on_off(self.config.storage.enabled),
                hint: "enter to toggle",
                action: SettingsAction::Storage,
            },
            SettingsItem {
                group: "storage",
                label: "retention",
                value: format!("{} days", self.config.storage.retention_days),
                hint: "←/→ to adjust",
                action: SettingsAction::Retention,
            },
            SettingsItem {
                group: "storage",
                label: "reset peaks",
                value: "session counters".to_string(),
                hint: "enter to reset",
                action: SettingsAction::ResetPeaks,
            },
            SettingsItem {
                group: "storage",
                label: "save configuration",
                value: "config.toml".to_string(),
                hint: "enter to save",
                action: SettingsAction::Save,
            },
        ]
    }

    pub fn move_settings(&mut self, delta: isize) {
        let len = self.settings_items().len();
        if len == 0 {
            return;
        }
        let next = self.settings_selected as isize + delta;
        self.settings_selected = next.clamp(0, len as isize - 1) as usize;
    }

    pub fn settings_activate(&mut self, index: usize) {
        let Some(item) = self.settings_items().into_iter().nth(index) else {
            return;
        };
        match item.action {
            SettingsAction::Theme => self.open_theme_picker(),
            SettingsAction::Animations => self.toggle_animations(),
            SettingsAction::Gridlines => {
                self.gridlines = !self.gridlines;
                self.notify(if self.gridlines {
                    "Gridlines on"
                } else {
                    "Gridlines off"
                });
            }
            SettingsAction::Units => {
                self.config.bits = !self.config.bits;
                self.notify(if self.config.bits {
                    "Units: bits/sec"
                } else {
                    "Units: bytes/sec"
                });
            }
            SettingsAction::UnitBase => self.toggle_iec(),
            SettingsAction::Scale => {
                self.scale_mode = self.scale_mode.next();
                self.notify(format!("Scale: {}", self.scale_mode.label()));
            }
            SettingsAction::Window => {
                self.window = self.window.next();
                self.notify(format!("Window: {}", self.window.label()));
            }
            SettingsAction::Interface => self.cycle_interface(),
            SettingsAction::Refresh => self.cycle_refresh(),
            SettingsAction::Retention => self.adjust_retention(7),
            SettingsAction::Storage => {
                self.config.storage.enabled = !self.config.storage.enabled;
                self.notify(if self.config.storage.enabled {
                    "History storage on"
                } else {
                    "History storage off"
                });
            }
            SettingsAction::ResetPeaks => self.reset_peaks(),
            SettingsAction::Save => match self.config.save() {
                Ok(()) => self.notify("Config saved"),
                Err(e) => self.notify(format!("Save failed: {e}")),
            },
        }
    }

    pub fn settings_adjust(&mut self, index: usize, delta: i32) {
        let Some(item) = self.settings_items().into_iter().nth(index) else {
            return;
        };
        match item.action {
            SettingsAction::Refresh => self.adjust_refresh(delta.signum() as i64 * 50),
            SettingsAction::Retention => self.adjust_retention(delta.signum() as i64 * 7),
            SettingsAction::Scale => {
                self.scale_mode = if delta < 0 {
                    self.scale_mode.prev()
                } else {
                    self.scale_mode.next()
                };
                self.notify(format!("Scale: {}", self.scale_mode.label()));
            }
            SettingsAction::Window => {
                self.window = if delta < 0 {
                    self.window.prev()
                } else {
                    self.window.next()
                };
                self.notify(format!("Window: {}", self.window.label()));
            }
            _ => self.settings_activate(index),
        }
    }

    fn adjust_refresh(&mut self, delta_ms: i64) {
        let current = parse_duration(&self.config.refresh)
            .map(|d| d.as_millis() as i64)
            .unwrap_or(100);
        let next = (current + delta_ms).clamp(50, 2000);
        self.config.refresh = format!("{next}ms");
        self.notify(format!("Sample rate: {next}ms"));
    }

    fn cycle_refresh(&mut self) {
        const PRESETS: &[u64] = &[50, 100, 250, 500, 1000, 2000];
        let current = parse_duration(&self.config.refresh)
            .map(|d| d.as_millis() as u64)
            .unwrap_or(100);
        let next = PRESETS
            .iter()
            .copied()
            .find(|v| *v > current)
            .unwrap_or(PRESETS[0]);
        self.config.refresh = format!("{next}ms");
        self.notify(format!("Sample rate: {next}ms"));
    }

    fn adjust_retention(&mut self, delta: i64) {
        let next = (self.config.storage.retention_days as i64 + delta).clamp(7, 365);
        self.config.storage.retention_days = next as u32;
        self.notify(format!("Retention: {next} days"));
    }

    pub fn clamp_palette(&mut self) {
        let len = palette_matches(&self.palette_query).len();
        if len == 0 {
            self.palette_selected = 0;
        } else if self.palette_selected >= len {
            self.palette_selected = len - 1;
        }
    }

    pub fn move_palette(&mut self, delta: isize) {
        let len = palette_matches(&self.palette_query).len();
        if len == 0 {
            self.palette_selected = 0;
            return;
        }
        let next = self.palette_selected as isize + delta;
        self.palette_selected = next.clamp(0, len as isize - 1) as usize;
    }

    pub fn run_palette_selection(&mut self) {
        let matches = palette_matches(&self.palette_query);
        if let Some(item) = matches.get(self.palette_selected) {
            let id = item.id;
            self.overlay = Overlay::None;
            self.palette_query.clear();
            self.palette_selected = 0;
            self.run_command(id);
        }
    }

    pub fn run_command(&mut self, id: CommandId) {
        match id {
            CommandId::Overview => self.view = View::Overview,
            CommandId::Processes => self.view = View::Processes,
            CommandId::Diagnostics => self.view = View::Diagnostics,
            CommandId::History => self.view = View::History,
            CommandId::Settings => self.view = View::Settings,
            CommandId::CycleInterface => self.cycle_interface(),
            CommandId::ToggleBits => {
                self.config.bits = !self.config.bits;
                self.notify(if self.config.bits {
                    "Units: bits/sec"
                } else {
                    "Units: bytes/sec"
                });
            }
            CommandId::ToggleIec => self.toggle_iec(),
            CommandId::CycleWindow => {
                self.window = self.window.next();
                self.notify(format!("Window: {}", self.window.label()));
            }
            CommandId::CycleScale => {
                self.scale_mode = self.scale_mode.next();
                self.notify(format!("Scale: {}", self.scale_mode.label()));
            }
            CommandId::ToggleGrid => {
                self.gridlines = !self.gridlines;
                self.notify(if self.gridlines {
                    "Gridlines on"
                } else {
                    "Gridlines off"
                });
            }
            CommandId::ToggleAnim => self.toggle_animations(),
            CommandId::ThemePicker => self.open_theme_picker(),
            CommandId::ResetPeaks => self.reset_peaks(),
            CommandId::ExportHistory => match self.export_history() {
                Ok(path) => self.notify(format!("Exported {}", path.display())),
                Err(e) => self.notify(format!("Export failed: {e}")),
            },
            CommandId::SaveConfig => match self.config.save() {
                Ok(()) => self.notify("Config saved"),
                Err(e) => self.notify(format!("Save failed: {e}")),
            },
            CommandId::Help => self.overlay = Overlay::Help,
            CommandId::Pause => {
                self.paused = !self.paused;
                self.notify(if self.paused { "Paused" } else { "Resumed" });
            }
            CommandId::Quit => self.should_quit = true,
        }
    }

    pub fn export_history(&self) -> anyhow::Result<PathBuf> {
        #[derive(Serialize)]
        struct ExportDay {
            date: String,
            rx_bytes: u64,
            tx_bytes: u64,
        }
        #[derive(Serialize)]
        struct ExportDoc {
            generated_at: String,
            session_rx: u64,
            session_tx: u64,
            days: Vec<ExportDay>,
        }

        let dir = if self.config.export.dir.is_empty() {
            data_dir()?.join("exports")
        } else {
            PathBuf::from(&self.config.export.dir)
        };
        std::fs::create_dir_all(&dir)?;

        let (session_rx, session_tx) = self.collector.session_totals();
        let doc = ExportDoc {
            generated_at: Local::now().to_rfc3339(),
            session_rx,
            session_tx,
            days: self
                .store
                .days
                .iter()
                .map(|(date, totals)| ExportDay {
                    date: date.clone(),
                    rx_bytes: totals.rx_bytes,
                    tx_bytes: totals.tx_bytes,
                })
                .collect(),
        };
        let path = dir.join(format!(
            "flow-history-{}.json",
            Local::now().format("%Y%m%d-%H%M%S")
        ));
        std::fs::write(&path, serde_json::to_string_pretty(&doc)?)?;
        Ok(path)
    }
}

#[allow(dead_code)]
fn on_off(on: bool) -> String {
    if on { "on" } else { "off" }.to_string()
}
