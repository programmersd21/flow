use crate::app::{App, ScaleMode};
use crate::format::{format_bytes, format_rate};
use crate::ui::bigdigits::{render_big_digits, split_hero_number};
use crate::ui::canvas::FlowBrailleWaveform;
use ratatui::Frame;
use ratatui::layout::{Alignment, Constraint, Direction, Layout, Rect};
use ratatui::style::{Modifier, Style};
use ratatui::text::{Line, Span};
use ratatui::widgets::Paragraph;

pub fn render(f: &mut Frame, app: &App, area: Rect) {
    let max_w = (area.width.saturating_sub(4)).min(96);
    let h_pad = (area.width.saturating_sub(max_w)) / 2;
    let content_area = Rect {
        x: area.x + h_pad,
        y: area.y,
        width: max_w,
        height: area.height,
    };

    let show_big_digits = area.height >= 21 && content_area.width >= 60;

    let chunks = Layout::default()
        .direction(Direction::Vertical)
        .constraints(if show_big_digits {
            vec![
                Constraint::Length(1),
                Constraint::Length(1),
                Constraint::Length(6),
                Constraint::Length(1),
                Constraint::Min(6),
                Constraint::Length(1),
                Constraint::Length(1),
                Constraint::Length(1),
            ]
        } else {
            vec![
                Constraint::Length(1),
                Constraint::Length(2),
                Constraint::Min(3),
                Constraint::Length(1),
                Constraint::Length(1),
                Constraint::Length(1),
            ]
        })
        .split(content_area);

    if show_big_digits {
        render_caption(f, app, chunks[0]);
        render_hero_digits_row(f, app, chunks[2]);
        render_waveform(f, app, chunks[4]);
        render_time_labels(f, app, chunks[5]);
        render_separator(f, app, chunks[6]);
        render_stats_row(f, app, chunks[7]);
    } else {
        render_caption(f, app, chunks[0]);
        render_compact_row(f, app, chunks[1]);
        render_waveform(f, app, chunks[2]);
        render_time_labels(f, app, chunks[3]);
        render_separator(f, app, chunks[4]);
        render_stats_row(f, app, chunks[5]);
    }
}

fn render_caption(f: &mut Frame, app: &App, area: Rect) {
    let t = &app.theme;
    let bits = app.config.bits;
    let iec = app.config.ui.iec;

    let left = Line::from(vec![
        Span::styled(
            "throughput",
            Style::default()
                .fg(t.text_soft)
                .add_modifier(Modifier::BOLD),
        ),
        Span::styled(
            format!("  ·  last {}", app.window.label()),
            Style::default().fg(t.text_dim),
        ),
    ]);
    let right_text = format!(
        "peak ↓ {}   ↑ {}",
        format_rate(app.peak_down, bits, iec),
        format_rate(app.peak_up, bits, iec)
    );
    let right = Line::from(vec![
        Span::styled("peak ", Style::default().fg(t.text_dim)),
        Span::styled(
            format!("↓ {}", format_rate(app.peak_down, bits, iec)),
            Style::default().fg(t.download_color(0.55)),
        ),
        Span::styled("   ", Style::default()),
        Span::styled(
            format!("↑ {}", format_rate(app.peak_up, bits, iec)),
            Style::default().fg(t.upload_color(0.55)),
        ),
    ]);

    let right_width = right_text.chars().count() as u16;
    if area.width > right_width + 24 {
        let cols = Layout::default()
            .direction(Direction::Horizontal)
            .constraints([Constraint::Min(20), Constraint::Length(right_width)])
            .split(area);
        f.render_widget(Paragraph::new(left), cols[0]);
        f.render_widget(Paragraph::new(right).alignment(Alignment::Right), cols[1]);
    } else {
        f.render_widget(Paragraph::new(left), area);
    }
}

fn render_hero_digits_row(f: &mut Frame, app: &App, area: Rect) {
    let t = &app.theme;
    let bits = app.config.bits;
    let iec = app.config.ui.iec;

    let (d_num, d_unit) = split_hero_number(app.smoothed_down, bits);
    let (u_num, u_unit) = split_hero_number(app.smoothed_up, bits);

    let d_rows = render_big_digits(&d_num);
    let u_rows = render_big_digits(&u_num);
    let (srx, stx) = app.collector.session_totals();

    let cols = Layout::default()
        .direction(Direction::Horizontal)
        .constraints([Constraint::Percentage(50), Constraint::Percentage(50)])
        .split(area);

    let mut d_lines = Vec::new();
    for (row, text) in d_rows.iter().enumerate() {
        let lift = 0.45 + 0.55 * (row as f64 / 4.0);
        d_lines.push(Line::from(Span::styled(
            text.clone(),
            Style::default()
                .fg(t.download_color(lift))
                .add_modifier(Modifier::BOLD),
        )));
    }
    d_lines.push(Line::from(vec![
        Span::styled(
            "↓ ",
            Style::default()
                .fg(t.download_color(0.8))
                .add_modifier(Modifier::BOLD),
        ),
        Span::styled(d_unit, Style::default().fg(t.text_muted)),
        Span::styled("  ·  session ", Style::default().fg(t.text_dim)),
        Span::styled(
            format_bytes(srx, iec),
            Style::default().fg(t.download_color(0.55)),
        ),
    ]));
    f.render_widget(
        Paragraph::new(d_lines).alignment(Alignment::Center),
        cols[0],
    );

    let mut u_lines = Vec::new();
    for (row, text) in u_rows.iter().enumerate() {
        let lift = 0.45 + 0.55 * (row as f64 / 4.0);
        u_lines.push(Line::from(Span::styled(
            text.clone(),
            Style::default()
                .fg(t.upload_color(lift))
                .add_modifier(Modifier::BOLD),
        )));
    }
    u_lines.push(Line::from(vec![
        Span::styled(
            "↑ ",
            Style::default()
                .fg(t.upload_color(0.8))
                .add_modifier(Modifier::BOLD),
        ),
        Span::styled(u_unit, Style::default().fg(t.text_muted)),
        Span::styled("  ·  session ", Style::default().fg(t.text_dim)),
        Span::styled(
            format_bytes(stx, iec),
            Style::default().fg(t.upload_color(0.55)),
        ),
    ]));
    f.render_widget(
        Paragraph::new(u_lines).alignment(Alignment::Center),
        cols[1],
    );
}

fn render_compact_row(f: &mut Frame, app: &App, area: Rect) {
    let t = &app.theme;
    let bits = app.config.bits;
    let iec = app.config.ui.iec;
    let d = format_rate(app.smoothed_down, bits, iec);
    let u = format_rate(app.smoothed_up, bits, iec);
    let (srx, stx) = app.collector.session_totals();

    let line1 = Line::from(vec![
        Span::styled(
            "↓ ",
            Style::default()
                .fg(t.download_color(0.8))
                .add_modifier(Modifier::BOLD),
        ),
        Span::styled(
            d,
            Style::default()
                .fg(t.text_bright)
                .add_modifier(Modifier::BOLD),
        ),
        Span::styled(
            "     ↑ ",
            Style::default()
                .fg(t.upload_color(0.8))
                .add_modifier(Modifier::BOLD),
        ),
        Span::styled(
            u,
            Style::default()
                .fg(t.text_bright)
                .add_modifier(Modifier::BOLD),
        ),
    ]);
    let line2 = Line::from(vec![
        Span::styled("session ", Style::default().fg(t.text_dim)),
        Span::styled(
            format!("↓ {}  ↑ {}", format_bytes(srx, iec), format_bytes(stx, iec)),
            Style::default().fg(t.text_muted),
        ),
    ]);
    f.render_widget(
        Paragraph::new(vec![line1, line2]).alignment(Alignment::Center),
        area,
    );
}

fn render_waveform(f: &mut Frame, app: &App, area: Rect) {
    let t = &app.theme;
    let count = (area.width as usize * 2).min(app.window.sample_count());
    let raw_down = app.history.down_series(count);
    let raw_up = app.history.up_series(count);

    if raw_down.is_empty() && raw_up.is_empty() {
        let line = Line::from(Span::styled(
            "waiting for traffic…",
            Style::default().fg(t.text_dim),
        ));
        let mid = Rect {
            x: area.x,
            y: area.y + area.height / 2,
            width: area.width,
            height: 1,
        };
        f.render_widget(Paragraph::new(line).alignment(Alignment::Center), mid);
        return;
    }

    let max_d = raw_down.iter().copied().fold(10_000.0_f64, f64::max) * 1.05;
    let max_u = raw_up.iter().copied().fold(10_000.0_f64, f64::max) * 1.05;
    let curve = match app.scale_mode {
        ScaleMode::Auto => 0.65,
        ScaleMode::Linear => 1.0,
        ScaleMode::Sqrt => 0.5,
    };

    let norm_down: Vec<f64> = raw_down
        .iter()
        .map(|&v| (v / max_d).clamp(0.0, 1.0).powf(curve))
        .collect();
    let norm_up: Vec<f64> = raw_up
        .iter()
        .map(|&v| (v / max_u).clamp(0.0, 1.0).powf(curve))
        .collect();

    f.render_widget(
        FlowBrailleWaveform {
            norm_down: &norm_down,
            norm_up: &norm_up,
            theme: t,
            grid: app.gridlines,
        },
        area,
    );
}

fn render_time_labels(f: &mut Frame, app: &App, area: Rect) {
    let t = &app.theme;
    let cols = Layout::default()
        .direction(Direction::Horizontal)
        .constraints([
            Constraint::Length(8),
            Constraint::Min(10),
            Constraint::Length(8),
        ])
        .split(area);

    f.render_widget(
        Paragraph::new(Line::from(Span::styled(
            app.window.span_label(),
            Style::default().fg(t.text_dim),
        ))),
        cols[0],
    );
    f.render_widget(
        Paragraph::new(Line::from(vec![
            Span::styled("↓ download", Style::default().fg(t.download_color(0.4))),
            Span::styled("   ", Style::default()),
            Span::styled("↑ upload", Style::default().fg(t.upload_color(0.4))),
        ]))
        .alignment(Alignment::Center),
        cols[1],
    );
    f.render_widget(
        Paragraph::new(Line::from(Span::styled(
            "now ▎",
            Style::default().fg(t.download_color(0.7)),
        )))
        .alignment(Alignment::Right),
        cols[2],
    );
}

fn render_separator(f: &mut Frame, app: &App, area: Rect) {
    let t = &app.theme;
    let line = Line::from(Span::styled(
        "─".repeat(area.width as usize),
        Style::default().fg(t.border()),
    ));
    f.render_widget(Paragraph::new(line), area);
}

fn render_stats_row(f: &mut Frame, app: &App, area: Rect) {
    let t = &app.theme;
    let iec = app.config.ui.iec;
    let (srx, stx) = app.collector.session_totals();
    let daily = app.store.today();
    let sep = Span::styled("   ·   ", Style::default().fg(t.text_dim));

    let mut parts = vec![
        Span::styled("today", Style::default().fg(t.text_dim)),
        Span::styled(" ↓ ", Style::default().fg(t.download_color(0.55))),
        Span::styled(
            format_bytes(daily.rx_bytes + srx, iec),
            Style::default()
                .fg(t.text_soft)
                .add_modifier(Modifier::BOLD),
        ),
        Span::styled(" ↑ ", Style::default().fg(t.upload_color(0.55))),
        Span::styled(
            format_bytes(daily.tx_bytes + stx, iec),
            Style::default()
                .fg(t.text_soft)
                .add_modifier(Modifier::BOLD),
        ),
        sep.clone(),
        Span::styled("session", Style::default().fg(t.text_dim)),
        Span::styled(" ↓ ", Style::default().fg(t.download_color(0.4))),
        Span::styled(format_bytes(srx, iec), Style::default().fg(t.text_muted)),
        Span::styled(" ↑ ", Style::default().fg(t.upload_color(0.4))),
        Span::styled(format_bytes(stx, iec), Style::default().fg(t.text_muted)),
    ];

    if let Some(target) = app.targets.first()
        && let Some(ms) = target.last_ms
    {
        parts.push(sep.clone());
        parts.push(Span::styled("ping ", Style::default().fg(t.text_dim)));
        let color = if ms >= 150.0 {
            t.bad
        } else if ms >= 60.0 {
            t.warn
        } else {
            t.good
        };
        parts.push(Span::styled(
            format!("{ms:.0}ms"),
            Style::default().fg(color),
        ));
    }

    parts.push(sep);
    parts.push(Span::styled("sockets ", Style::default().fg(t.text_dim)));
    parts.push(Span::styled(
        app.connections.len().to_string(),
        Style::default().fg(t.text_soft),
    ));

    f.render_widget(
        Paragraph::new(Line::from(parts)).alignment(Alignment::Center),
        area,
    );
}
