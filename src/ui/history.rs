use crate::app::App;
use crate::format::format_bytes;
use crate::theme::Theme;
use chrono::Local;
use ratatui::Frame;
use ratatui::layout::{Alignment, Constraint, Direction, Layout, Rect};
use ratatui::style::{Modifier, Style};
use ratatui::text::{Line, Span};
use ratatui::widgets::{Block, BorderType, Borders, Cell, Paragraph, Row, Table};

const BLOCKS: [char; 8] = ['▏', '▎', '▍', '▌', '▋', '▊', '▉', '█'];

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
            format!(" daily traffic · {} days ", app.store.days.len()),
            Style::default().fg(t.text_soft),
        ));
    let inner = block.inner(table_area);

    if app.store.days.is_empty() {
        f.render_widget(block, table_area);
        render_empty(f, app, inner);
        return;
    }

    let today = Local::now().format("%Y-%m-%d").to_string();
    let days: Vec<(&String, &crate::history::DailyTotals)> = app.store.days.iter().rev().collect();
    let max_total = days
        .iter()
        .map(|(_, v)| v.rx_bytes.saturating_add(v.tx_bytes))
        .max()
        .unwrap_or(1)
        .max(1);

    let bar_width = table_area.width.saturating_sub(64).clamp(6, 28) as usize;

    let header = Row::new(vec![
        Cell::from(""),
        Cell::from("date"),
        Cell::from("download"),
        Cell::from("upload"),
        Cell::from("total"),
        Cell::from("share"),
    ])
    .style(Style::default().fg(t.text_dim).add_modifier(Modifier::BOLD));

    let data_rows = inner.height.saturating_sub(1) as usize;
    let offset = scroll_offset(app.history_selected, data_rows.max(1));

    let rows: Vec<Row> = days
        .iter()
        .enumerate()
        .skip(offset)
        .take(data_rows.max(1))
        .map(|(i, (date, totals))| {
            let selected = i == app.history_selected;
            let is_today = **date == today;
            let base = if selected {
                Style::default()
                    .bg(t.selection())
                    .fg(t.text_bright)
                    .add_modifier(Modifier::BOLD)
            } else {
                Style::default().fg(t.text_secondary())
            };
            let total = totals.rx_bytes.saturating_add(totals.tx_bytes);
            let date_label = if is_today {
                format!("{date} ·")
            } else {
                (*date).clone()
            };
            Row::new(vec![
                Cell::from(Span::styled(
                    if selected { "▌" } else { " " },
                    Style::default().fg(if selected { t.accent } else { t.text_dim }),
                )),
                Cell::from(Span::styled(
                    date_label,
                    if is_today {
                        Style::default().fg(t.accent).add_modifier(Modifier::BOLD)
                    } else {
                        Style::default().fg(t.text_soft)
                    },
                )),
                Cell::from(Span::styled(
                    format_bytes(totals.rx_bytes, app.config.ui.iec),
                    Style::default().fg(t.download_color(0.65)),
                )),
                Cell::from(Span::styled(
                    format_bytes(totals.tx_bytes, app.config.ui.iec),
                    Style::default().fg(t.upload_color(0.65)),
                )),
                Cell::from(Span::styled(
                    format_bytes(total, app.config.ui.iec),
                    Style::default().fg(t.text_bright),
                )),
                Cell::from(share_bar(
                    t,
                    totals.rx_bytes,
                    totals.tx_bytes,
                    max_total,
                    bar_width,
                )),
            ])
            .style(base)
        })
        .collect();

    let table = Table::new(
        rows,
        [
            Constraint::Length(2),
            Constraint::Length(12),
            Constraint::Length(12),
            Constraint::Length(12),
            Constraint::Length(12),
            Constraint::Min(6),
        ],
    )
    .header(header)
    .block(block)
    .column_spacing(1);
    f.render_widget(table, table_area);
}

fn render_summary(f: &mut Frame, app: &App, area: Rect) {
    let t = &app.theme;
    let iec = app.config.ui.iec;
    let total_rx: u64 = app.store.days.values().map(|v| v.rx_bytes).sum();
    let total_tx: u64 = app.store.days.values().map(|v| v.tx_bytes).sum();
    let days = app.store.days.len().max(1) as u64;
    let avg = total_rx.saturating_add(total_tx) / days;

    let left = Line::from(vec![
        Span::styled("total ", Style::default().fg(t.text_dim)),
        Span::styled("↓ ", Style::default().fg(t.download_color(0.55))),
        Span::styled(
            format_bytes(total_rx, iec),
            Style::default().fg(t.text_soft),
        ),
        Span::styled("  ↑ ", Style::default().fg(t.upload_color(0.55))),
        Span::styled(
            format_bytes(total_tx, iec),
            Style::default().fg(t.text_soft),
        ),
        Span::styled("   ·   avg/day ", Style::default().fg(t.text_dim)),
        Span::styled(format_bytes(avg, iec), Style::default().fg(t.text_muted)),
    ]);
    let right = Line::from(vec![
        Span::styled("e", Style::default().fg(t.text_soft)),
        Span::styled(" export JSON ", Style::default().fg(t.text_dim)),
    ]);
    if area.width > 70 {
        let cols = Layout::default()
            .direction(Direction::Horizontal)
            .constraints([Constraint::Min(30), Constraint::Length(16)])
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
            "no history yet",
            Style::default().fg(t.text_muted),
        )),
        Line::from(Span::styled(
            "daily totals accumulate while flow is running",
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

fn share_bar<'a>(t: &Theme, rx: u64, tx: u64, max_total: u64, width: usize) -> Line<'a> {
    if width == 0 || max_total == 0 {
        return Line::from("");
    }
    let total = rx.saturating_add(tx);
    let eighths =
        ((total as f64 / max_total as f64).clamp(0.0, 1.0) * (width * 8) as f64).round() as usize;
    let full = eighths / 8;
    let rem = eighths % 8;
    let rx_share = if total == 0 {
        0.0
    } else {
        rx as f64 / total as f64
    };
    let rx_cells = (rx_share * full as f64).round() as usize;

    let mut spans = Vec::new();
    for i in 0..width {
        let glyph = if i < full {
            '█'
        } else if i == full && rem > 0 {
            BLOCKS[rem - 1]
        } else {
            ' '
        };
        let color = if glyph == ' ' {
            t.text_dim
        } else if i < rx_cells {
            t.download_color(0.65)
        } else {
            t.upload_color(0.65)
        };
        spans.push(Span::styled(glyph.to_string(), Style::default().fg(color)));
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
