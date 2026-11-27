mod animate;
mod app;
mod config;
mod format;
mod history;
mod network;
mod terminal;
mod theme;
#[cfg(test)]
mod tui_tests;
mod ui;

use app::{App, Overlay, View};
use clap::Parser;
use config::{Config, parse_duration};
use crossterm::event::{self, Event, KeyCode, KeyEvent, KeyModifiers};
use format::{FormatContext, format_bytes, format_rate, render_template};
use history::PersistentStore;
use network::Collector;
use network::diagnostics::probe_tcp;
use network::processes::list_connections;
use serde::Serialize;
use std::io::{self, IsTerminal, Write};
use std::sync::mpsc;
use std::thread;
use std::time::{Duration, Instant};
use theme::BUILTIN_THEMES;

#[derive(Parser, Debug)]
#[command(name = "flow", version, about = "Your network, in motion.")]
struct Cli {
    /// Single-line mode for tmux/status bars
    #[arg(long)]
    tiny: bool,
    /// Graphs-only mini mode
    #[arg(long)]
    mini: bool,
    /// Numbers-only compact mode
    #[arg(long)]
    compact: bool,
    /// One-shot JSON snapshot, then exit
    #[arg(long)]
    json: bool,
    /// Continuous newline-delimited JSON output
    #[arg(long)]
    json_stream: bool,
    /// One-shot plain-text snapshot, then exit
    #[arg(long)]
    once: bool,
    /// Force a specific network interface
    #[arg(long)]
    interface: Option<String>,
    /// Sampling interval (e.g. 250ms, 1s)
    #[arg(long)]
    refresh: Option<String>,
    /// Disable ANSI color output
    #[arg(long)]
    no_color: bool,
    /// Display throughput in bits/sec instead of bytes/sec
    #[arg(long)]
    bits: bool,
    /// Template string for custom formatting
    #[arg(long)]
    format: Option<String>,
    /// Override active theme
    #[arg(long)]
    theme: Option<String>,
    /// Disable animations (reduced motion)
    #[arg(long)]
    no_anim: bool,
    /// Start view: overview|processes|diagnostics|history|settings
    #[arg(long)]
    view: Option<String>,
    /// Ping target host
    #[arg(long)]
    ping: Option<String>,
    /// Clear persisted history, then exit
    #[arg(long)]
    reset_history: bool,
}

#[derive(Serialize)]
struct JsonSnapshot {
    interface: String,
    down_bps: f64,
    up_bps: f64,
    down: String,
    up: String,
    session_rx: u64,
    session_tx: u64,
    rx_packets_sec: f64,
    tx_packets_sec: f64,
}

fn main() -> anyhow::Result<()> {
    let cli = Cli::parse();

    if cli.reset_history {
        PersistentStore::reset()?;
        println!("flow: history cleared");
        return Ok(());
    }

    let mut cfg = Config::load();
    if let Some(ref iface) = cli.interface {
        cfg.interface = iface.clone();
    }
    if let Some(ref r) = cli.refresh {
        cfg.refresh = r.clone();
    }
    if cli.no_color {
        cfg.no_color = true;
    }
    if cli.bits {
        cfg.bits = true;
    }
    if cli.no_anim {
        cfg.no_anim = true;
    }
    if let Some(ref t) = cli.theme {
        cfg.theme = t.clone();
    }
    if let Some(ref p) = cli.ping {
        cfg.ping_target = p.clone();
        if !cfg.latency.targets.contains(p) {
            cfg.latency.targets.insert(0, p.clone());
        }
    }

    let refresh = cli
        .refresh
        .as_deref()
        .and_then(parse_duration)
        .unwrap_or_else(|| cfg.refresh_duration());

    if cli.json_stream {
        return run_json_stream(&cfg, refresh);
    }
    if cli.json || cli.once {
        return run_once(&cfg, cli.json, refresh);
    }
    if let Some(ref tmpl) = cli.format {
        return run_format(&cfg, tmpl, refresh);
    }
    if cli.tiny || !io::stdout().is_terminal() {
        return run_tiny(&cfg, refresh);
    }

    run_tui(cfg, cli.view.as_deref(), refresh)
}

fn run_tiny(cfg: &Config, refresh: Duration) -> anyhow::Result<()> {
    let mut col = Collector::new(cfg.interface.clone());
    thread::sleep(refresh.min(Duration::from_millis(200)));
    let s = col.sample();
    let d = format_rate(s.down_bps, cfg.bits, cfg.ui.iec);
    let u = format_rate(s.up_bps, cfg.bits, cfg.ui.iec);
    println!("↓ {d} ↑ {u} [{}]", s.interface);
    Ok(())
}

fn run_once(cfg: &Config, as_json: bool, refresh: Duration) -> anyhow::Result<()> {
    let mut col = Collector::new(cfg.interface.clone());
    thread::sleep(refresh.min(Duration::from_millis(200)));
    let s = col.sample();
    let (srx, stx) = col.session_totals();
    if as_json {
        let snap = JsonSnapshot {
            interface: s.interface,
            down_bps: s.down_bps,
            up_bps: s.up_bps,
            down: format_rate(s.down_bps, cfg.bits, cfg.ui.iec),
            up: format_rate(s.up_bps, cfg.bits, cfg.ui.iec),
            session_rx: srx,
            session_tx: stx,
            rx_packets_sec: s.rx_packets_sec,
            tx_packets_sec: s.tx_packets_sec,
        };
        println!("{}", serde_json::to_string(&snap)?);
    } else {
        println!(
            "interface={} down={} up={}",
            s.interface,
            format_rate(s.down_bps, cfg.bits, cfg.ui.iec),
            format_rate(s.up_bps, cfg.bits, cfg.ui.iec)
        );
    }
    Ok(())
}

fn run_json_stream(cfg: &Config, refresh: Duration) -> anyhow::Result<()> {
    let mut col = Collector::new(cfg.interface.clone());
    let mut out = io::stdout().lock();
    loop {
        thread::sleep(refresh);
        let s = col.sample();
        let (srx, stx) = col.session_totals();
        let snap = JsonSnapshot {
            interface: s.interface,
            down_bps: s.down_bps,
            up_bps: s.up_bps,
            down: format_rate(s.down_bps, cfg.bits, cfg.ui.iec),
            up: format_rate(s.up_bps, cfg.bits, cfg.ui.iec),
            session_rx: srx,
            session_tx: stx,
            rx_packets_sec: s.rx_packets_sec,
            tx_packets_sec: s.tx_packets_sec,
        };
        serde_json::to_writer(&mut out, &snap)?;
        out.write_all(b"\n")?;
        out.flush()?;
    }
}

fn run_format(cfg: &Config, tmpl: &str, refresh: Duration) -> anyhow::Result<()> {
    let mut col = Collector::new(cfg.interface.clone());
    thread::sleep(refresh.min(Duration::from_millis(200)));
    let s = col.sample();
    let (srx, stx) = col.session_totals();
    let down = format_rate(s.down_bps, cfg.bits, cfg.ui.iec);
    let up = format_rate(s.up_bps, cfg.bits, cfg.ui.iec);
    let srx_s = format_bytes(srx, cfg.ui.iec);
    let stx_s = format_bytes(stx, cfg.ui.iec);
    let ctx = FormatContext {
        down: &down,
        up: &up,
        interface: &s.interface,
        latency: "—",
        session_rx: &srx_s,
        session_tx: &stx_s,
        daily_rx: &srx_s,
        daily_tx: &stx_s,
        peak_down: &down,
        peak_up: &up,
    };
    println!("{}", render_template(tmpl, &ctx));
    Ok(())
}

fn run_tui(cfg: Config, start_view: Option<&str>, refresh: Duration) -> anyhow::Result<()> {
    terminal::install_panic_hook();
    let mut term = terminal::init()?;
    let mut app = App::new(cfg);

    if let Some(v) = start_view {
        let view = match v.to_lowercase().as_str() {
            "processes" => View::Processes,
            "diagnostics" => View::Diagnostics,
            "history" => View::History,
            "settings" => View::Settings,
            _ => View::Overview,
        };
        app.set_view(view);
    }

    // Bounded channel for diagnostic probes
    let (diag_tx, diag_rx) = mpsc::sync_channel::<(usize, Option<f64>)>(16);
    let targets: Vec<String> = app.targets.iter().map(|t| t.target.clone()).collect();
    thread::spawn(move || {
        loop {
            for (idx, target) in targets.iter().enumerate() {
                let rtt = probe_tcp(target, Duration::from_secs(2));
                if diag_tx.send((idx, rtt)).is_err() {
                    return;
                }
            }
            thread::sleep(Duration::from_secs(2));
        }
    });

    let mut last_sample = Instant::now();
    let mut last_frame = Instant::now();
    let mut last_proc_refresh = Instant::now() - Duration::from_secs(10);

    while !app.should_quit {
        let dt = last_frame.elapsed().as_secs_f64().min(0.1);
        last_frame = Instant::now();
        app.tick_animation(dt);

        term.draw(|f| ui::render(f, &app))?;

        if event::poll(Duration::from_millis(33))?
            && let Event::Key(key) = event::read()?
        {
            handle_key(&mut app, key);
        }

        if last_sample.elapsed() >= refresh {
            let s = app.collector.sample();
            app.on_sample(s);
            last_sample = Instant::now();
        }

        while let Ok((idx, rtt)) = diag_rx.try_recv() {
            if let Some(tg) = app.targets.get_mut(idx) {
                tg.record(rtt);
            }
        }

        if app.view == View::Processes && last_proc_refresh.elapsed() >= Duration::from_secs(2) {
            app.connections = list_connections();
            last_proc_refresh = Instant::now();
        }
    }

    let (srx, stx) = app.collector.session_totals();
    app.store.add_today(srx, stx);
    let _ = app.store.save();
    terminal::restore()?;
    Ok(())
}

fn handle_key(app: &mut App, key: KeyEvent) {
    if key.modifiers.contains(KeyModifiers::CONTROL) && key.code == KeyCode::Char('c') {
        app.should_quit = true;
        return;
    }

    match app.overlay {
        Overlay::Help => {
            if matches!(
                key.code,
                KeyCode::Esc | KeyCode::Char('?') | KeyCode::Char('q')
            ) {
                app.overlay = Overlay::None;
            }
            return;
        }
        Overlay::ThemePicker => {
            match key.code {
                KeyCode::Esc => app.cancel_theme(),
                KeyCode::Up | KeyCode::Char('k') => {
                    let next = app.theme_selected.saturating_sub(1);
                    app.preview_theme(next);
                }
                KeyCode::Down | KeyCode::Char('j') => {
                    if app.theme_selected + 1 < BUILTIN_THEMES.len() {
                        app.preview_theme(app.theme_selected + 1);
                    }
                }
                KeyCode::Enter => app.confirm_theme(),
                _ => {}
            }
            return;
        }
        Overlay::CommandPalette => {
            match key.code {
                KeyCode::Esc => {
                    app.overlay = Overlay::None;
                    app.palette_query.clear();
                }
                KeyCode::Backspace => {
                    app.palette_query.pop();
                    app.clamp_palette();
                }
                KeyCode::Up | KeyCode::Char('k') => app.move_palette(-1),
                KeyCode::Down | KeyCode::Char('j') => app.move_palette(1),
                KeyCode::Enter => app.run_palette_selection(),
                KeyCode::Char(c) => {
                    app.palette_query.push(c);
                    app.clamp_palette();
                }
                _ => {}
            }
            return;
        }
        Overlay::None => {}
    }

    if app.view == View::Processes && app.proc_searching {
        match key.code {
            KeyCode::Esc | KeyCode::Enter => app.proc_searching = false,
            KeyCode::Backspace => {
                app.proc_filter.pop();
            }
            KeyCode::Char(c) => app.proc_filter.push(c),
            _ => {}
        }
        return;
    }

    match key.code {
        KeyCode::Char('q') => app.should_quit = true,
        KeyCode::Char('1') => app.view = View::Overview,
        KeyCode::Char('2') => app.view = View::Processes,
        KeyCode::Char('3') => app.view = View::Diagnostics,
        KeyCode::Char('4') => app.view = View::History,
        KeyCode::Char('5') => app.view = View::Settings,
        KeyCode::Tab => app.view = app.view.next(),
        KeyCode::BackTab => app.view = app.view.prev(),
        KeyCode::Up | KeyCode::Char('k') => match app.view {
            View::Processes => app.move_proc(-1),
            View::Diagnostics => app.move_diag(-1),
            View::History => app.move_history(-1),
            View::Settings => app.move_settings(-1),
            View::Overview => {}
        },
        KeyCode::Down | KeyCode::Char('j') => match app.view {
            View::Processes => app.move_proc(1),
            View::Diagnostics => app.move_diag(1),
            View::History => app.move_history(1),
            View::Settings => app.move_settings(1),
            View::Overview => {}
        },
        KeyCode::Left | KeyCode::Char('h') => {
            if app.view == View::Settings {
                app.settings_adjust(app.settings_selected, -1);
            }
        }
        KeyCode::Right | KeyCode::Char('l') => {
            if app.view == View::Settings {
                app.settings_adjust(app.settings_selected, 1);
            }
        }
        KeyCode::Enter => {
            if app.view == View::Settings {
                app.settings_activate(app.settings_selected);
            }
        }
        KeyCode::Char('e') => {
            if app.view == View::History {
                match app.export_history() {
                    Ok(p) => app.notify(format!("exported {}", p.display())),
                    Err(e) => app.notify(format!("export failed: {e}")),
                }
            }
        }
        KeyCode::Char('?') => app.overlay = Overlay::Help,
        KeyCode::Char('/') => {
            if app.view == View::Processes {
                app.proc_searching = true;
            } else {
                app.overlay = Overlay::CommandPalette;
            }
        }
        KeyCode::Char('t') => app.open_theme_picker(),
        KeyCode::Char(' ') => {
            app.paused = !app.paused;
            app.notify(if app.paused { "Paused" } else { "Resumed" });
        }
        KeyCode::Char('i') => app.cycle_interface(),
        KeyCode::Char('b') => {
            app.config.bits = !app.config.bits;
            app.notify(if app.config.bits {
                "Units: bits/sec"
            } else {
                "Units: bytes/sec"
            });
        }
        KeyCode::Char('w') => {
            app.window = app.window.next();
            app.notify(format!("Window: {}", app.window.label()));
        }
        KeyCode::Char('s') => {
            if app.view == View::Processes {
                app.proc_sort = app.proc_sort.next();
            } else {
                app.scale_mode = app.scale_mode.next();
                app.notify(format!("Scale: {}", app.scale_mode.label()));
            }
        }
        KeyCode::Char('g') => {
            app.gridlines = !app.gridlines;
        }
        KeyCode::Char('r') => app.reset_peaks(),
        KeyCode::Char('S') => {
            if let Err(e) = app.config.save() {
                app.notify(format!("Save failed: {e}"));
            } else {
                app.notify("Config saved");
            }
        }
        KeyCode::Esc => {
            app.proc_filter.clear();
        }
        _ => {}
    }
}
