use crate::app::App;
use crate::network::diagnostics::TargetStats;
use crate::theme::Theme;
use ratatui::Frame;
use ratatui::layout::{Alignment, Constraint, Direction, Layout, Rect};
use ratatui::style::{Modifier, Style};
use ratatui::text::{Line, Span};
use ratatui::widgets::{Block, BorderType, Borders, Cell, Paragraph, Row, Table};

const BLOCKS: [char; 8] = ['▁', '▂', '▃', '▄', '▅', '▆', '▇', '█'];

pub fn render(f: &mut Frame, app: &App, area: Rect) {
    let t = &app.theme;
    let chunks = Layout::default()
        .direction(Direction::Vertical)
        .constraints([Constraint::Length(1), Constraint::Min(4)])
        .split(area);

    render_summary(f, app, chunks[0]);

    let table_area = chunks[1];
    let block = Block::default()
        .borders(Borders::ALL)
        .border_type(BorderType::Rounded)
        .border_style(Style::default().fg(t.border()))
        .title(Span::styled(
            format!(" latency probes · {} targets ", app.targets.len()),
            Style::default().fg(t.text_soft),
        ));
    let inner = block.inner(table_area);

    if app.targets.is_empty() {
        f.render_widget(block, table_area);
        render_empty(f, app, inner);
        return;
    }

    let wide = table_area.width >= 104;
    let medium = table_area.width >= 86;

    let mut widths = vec![Constraint::Length(2), Constraint::Min(16)];
    let mut header_cells = vec![Cell::from(""), Cell::from("target")];
    if medium {
        widths.push(Constraint::Length(10));
        header_cells.push(Cell::from("method"));
    }
    widths.push(Constraint::Length(12));
    header_cells.push(Cell::from("status"));
    widths.push(Constraint::Length(9));
    header_cells.push(Cell::from("last"));
    if wide {
        widths.push(Constraint::Length(9));
        header_cells.push(Cell::from("min"));
    }
    widths.push(Constraint::Length(9));
    header_cells.push(Cell::from("avg"));
    if wide {
        widths.push(Constraint::Length(9));
        header_cells.push(Cell::from("jitter"));
    }
    widths.push(Constraint::Length(7));
    header_cells.push(Cell::from("loss"));
    widths.push(Constraint::Min(12));
    header_cells.push(Cell::from("trend"));
    let header =
        Row::new(header_cells).style(Style::default().fg(t.text_dim).add_modifier(Modifier::BOLD));

    let data_rows = inner.height.saturating_sub(1) as usize;
    let offset = scroll_offset(app.diag_selected, data_rows.max(1));

    let rows: Vec<Row> = app
        .targets
        .iter()
        .enumerate()
        .skip(offset)
        .take(data_rows.max(1))
        .map(|(i, target)| {
            let selected = i == app.diag_selected;
            let base = if selected {
                Style::default()
                    .bg(t.selection())
                    .fg(t.text_bright)
                    .add_modifier(Modifier::BOLD)
            } else {
                Style::default().fg(t.text_secondary())
            };
            let (status, status_color) = status_of(t, target);
            let mut cells = vec![
                Cell::from(Span::styled(
                    if selected { "▌" } else { " " },
                    Style::default().fg(if selected { t.accent } else { t.text_dim }),
                )),
                Cell::from(Span::styled(target.target.clone(), base)),
            ];
            if medium {
                cells.push(Cell::from(Span::styled(
                    target.probe_method,
                    Style::default().fg(t.text_dim),
                )));
            }
            cells.push(Cell::from(Span::styled(
                status,
                Style::default().fg(status_color),
            )));
            cells.push(Cell::from(fmt_ms(target.last_ms, t)));
            if wide {
                cells.push(Cell::from(fmt_ms(target.min_ms, t)));
            }
            cells.push(Cell::from(fmt_ms(target.avg_ms, t)));
            if wide {
                cells.push(Cell::from(fmt_ms(target.jitter_ms, t)));
            }
            cells.push(Cell::from(Span::styled(
                format!("{:.1}%", target.failure_rate()),
                Style::default().fg(if target.failure_rate() > 5.0 {
                    t.bad
                } else if target.failure_rate() > 0.0 {
                    t.warn
                } else {
                    t.text_muted
                }),
            )));
            cells.push(Cell::from(sparkline_line(t, target)));
            Row::new(cells).style(base)
        })
        .collect();

    let table = Table::new(rows, widths)
        .header(header)
        .block(block)
        .column_spacing(1);
    f.render_widget(table, table_area);
}

fn render_summary(f: &mut Frame, app: &App, area: Rect) {
    let t = &app.theme;
    let reachable = app.targets.iter().filter(|tg| tg.reachable).count();
    let total = app.targets.len();
    let best = app
        .targets
        .iter()
        .filter_map(|tg| tg.last_ms)
        .fold(None, |acc: Option<f64>, v| {
            Some(acc.map_or(v, |m| m.min(v)))
        });
    let loss = if total == 0 {
        0.0
    } else {
        app.targets.iter().map(|tg| tg.failure_rate()).sum::<f64>() / total as f64
    };

    let left = Line::from(vec![
        Span::styled("reachable ", Style::default().fg(t.text_dim)),
        Span::styled(
            format!("{reachable}/{total}"),
            Style::default()
                .fg(if reachable == total { t.good } else { t.warn })
                .add_modifier(Modifier::BOLD),
        ),
        Span::styled("   ·   best ", Style::default().fg(t.text_dim)),
        Span::styled(
            best.map(|v| format!("{v:.0}ms"))
                .unwrap_or_else(|| "—".to_string()),
            Style::default().fg(t.text_soft),
        ),
        Span::styled("   ·   avg loss ", Style::default().fg(t.text_dim)),
        Span::styled(
            format!("{loss:.1}%"),
            Style::default().fg(if loss > 5.0 { t.bad } else { t.text_soft }),
        ),
    ]);
    let right = Line::from(Span::styled(
        "tcp connect · every 2s ",
        Style::default().fg(t.text_dim),
    ));
    if area.width > 70 {
        let cols = Layout::default()
            .direction(Direction::Horizontal)
            .constraints([Constraint::Min(30), Constraint::Length(26)])
            .split(area);
        f.render_widget(Paragraph::new(left), cols[0]);
        f.render_widget(Paragraph::new(right).alignment(Alignment::Right), cols[1]);
    } else {
        f.render_widget(Paragraph::new(left), area);
    }
}

fn render_empty(f: &mut Frame, app: &App, area: Rect) {
    let t = &app.theme;
    if area.height < 3 {
        return;
    }
    let lines = vec![
        Line::from(Span::styled(
            "no probe targets configured",
            Style::default().fg(t.text_muted),
        )),
        Line::from(Span::styled(
            "add latency.targets in config.toml",
            Style::default().fg(t.text_dim),
        )),
    ];
    let rect = Rect {
        x: area.x,
        y: area.y + area.height / 2 - 1,
        width: area.width,
        height: 2,
    };
    f.render_widget(Paragraph::new(lines).alignment(Alignment::Center), rect);
}

fn status_of(t: &Theme, target: &TargetStats) -> (&'static str, ratatui::style::Color) {
    if target.sent == 0 {
        ("◌ pending", t.text_dim)
    } else if target.reachable {
        ("● reachable", t.good)
    } else {
        ("○ unreachable", t.bad)
    }
}

fn fmt_ms(value: Option<f64>, t: &Theme) -> Span<'static> {
    match value {
        Some(v) => {
            let color = if v >= 150.0 {
                t.bad
            } else if v >= 60.0 {
                t.warn
            } else {
                t.text_soft
            };
            Span::styled(format!("{v:.1}ms"), Style::default().fg(color))
        }
        None => Span::styled("—", Style::default().fg(t.text_dim)),
    }
}

fn sparkline_line<'a>(t: &Theme, target: &TargetStats) -> Line<'a> {
    let values: Vec<Option<f64>> = target.recent.iter().copied().collect();
    if values.is_empty() {
        return Line::from(Span::styled("—", Style::default().fg(t.text_dim)));
    }
    let max = values
        .iter()
        .flatten()
        .copied()
        .fold(0.0_f64, f64::max)
        .max(0.0001);
    let color = if target.reachable { t.good } else { t.bad };
    let mut spans = Vec::with_capacity(values.len());
    for value in values {
        match value {
            Some(v) => {
                let idx = ((v / max).clamp(0.0, 1.0) * 7.0).round() as usize;
                spans.push(Span::styled(
                    BLOCKS[idx].to_string(),
                    Style::default().fg(color),
                ));
            }
            None => spans.push(Span::styled("·", Style::default().fg(t.text_dim))),
        }
    }
    Line::from(spans)
}

fn scroll_offset(selected: usize, visible: usize) -> usize {
    if visible == 0 || selected < visible {
        0
    } else {
        selected + 1 - visible
    }
}
