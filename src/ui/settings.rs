use crate::app::App;
use ratatui::Frame;
use ratatui::layout::{Alignment, Constraint, Direction, Layout, Rect};
use ratatui::style::{Modifier, Style};
use ratatui::text::{Line, Span};
use ratatui::widgets::{Block, BorderType, Borders, Cell, Paragraph, Row, Table};

pub fn render(f: &mut Frame, app: &App, area: Rect) {
    let t = &app.theme;

    // Center a max-width content area
    let max_w = (area.width.saturating_sub(4)).min(96);
    let h_pad = (area.width.saturating_sub(max_w)) / 2;
    let content = Rect {
        x: area.x + h_pad,
        y: area.y,
        width: max_w,
        height: area.height,
    };

    let chunks = Layout::default()
        .direction(Direction::Vertical)
        .constraints([Constraint::Length(1), Constraint::Min(4)])
        .split(content);

    // Summary line
    let summary = Line::from(vec![
        Span::styled(
            "settings",
            Style::default()
                .fg(t.text_soft)
                .add_modifier(Modifier::BOLD),
        ),
        Span::styled("  ·  ", Style::default().fg(t.text_dim)),
        Span::styled(
            "[S] save config   [↑↓] navigate   [←→ / enter] adjust",
            Style::default().fg(t.text_dim),
        ),
    ]);
    f.render_widget(Paragraph::new(summary), chunks[0]);

    let items = [
        ("interface", app.latest.interface.clone(), "[i] cycle"),
        ("theme", app.config.theme.clone(), "[t] pick"),
        (
            "units",
            if app.config.bits {
                "bits/sec".into()
            } else {
                "bytes/sec".into()
            },
            "[b] toggle",
        ),
        ("scale mode", app.scale_mode.label().into(), "[s] cycle"),
        ("time window", app.window.label().into(), "[w] cycle"),
        (
            "gridlines",
            if app.gridlines { "on" } else { "off" }.into(),
            "[g] toggle",
        ),
        (
            "animations",
            if app.config.animations_enabled() {
                "on"
            } else {
                "off"
            }
            .into(),
            "[a] toggle",
        ),
        (
            "refresh interval",
            app.config.refresh.clone(),
            "[+/-] adjust",
        ),
        (
            "storage retention",
            format!("{} days", app.config.storage.retention_days),
            "config.toml",
        ),
    ];

    let header = Row::new(vec![
        Cell::from(Span::styled(
            "setting",
            Style::default().fg(t.text_dim).add_modifier(Modifier::BOLD),
        )),
        Cell::from(Span::styled(
            "value",
            Style::default().fg(t.text_dim).add_modifier(Modifier::BOLD),
        )),
        Cell::from(Span::styled(
            "control",
            Style::default().fg(t.text_dim).add_modifier(Modifier::BOLD),
        )),
    ]);

    let rows: Vec<Row> = items
        .iter()
        .enumerate()
        .map(|(i, (k, v, hint))| {
            let selected = i == app.settings_selected;
            if selected {
                Row::new(vec![
                    Cell::from(Span::styled(
                        *k,
                        Style::default()
                            .fg(t.text_bright)
                            .add_modifier(Modifier::BOLD),
                    )),
                    Cell::from(Span::styled(
                        v.clone(),
                        Style::default().fg(t.accent).add_modifier(Modifier::BOLD),
                    )),
                    Cell::from(Span::styled(*hint, Style::default().fg(t.text_muted))),
                ])
                .style(Style::default().bg(t.selection()))
            } else {
                Row::new(vec![
                    Cell::from(Span::styled(*k, Style::default().fg(t.text_soft))),
                    Cell::from(Span::styled(v.clone(), Style::default().fg(t.accent))),
                    Cell::from(Span::styled(*hint, Style::default().fg(t.text_dim))),
                ])
            }
        })
        .collect();

    let table = Table::new(
        rows,
        [
            Constraint::Min(22),
            Constraint::Length(16),
            Constraint::Length(16),
        ],
    )
    .header(header)
    .block(
        Block::default()
            .borders(Borders::ALL)
            .border_type(BorderType::Rounded)
            .border_style(Style::default().fg(t.border()))
            .title(Span::styled(
                " settings ",
                Style::default().fg(t.accent).add_modifier(Modifier::BOLD),
            ))
            .title_alignment(Alignment::Center),
    )
    .column_spacing(2)
    .row_highlight_style(Style::default().bg(t.selection()));

    f.render_widget(table, chunks[1]);
}
