pub mod bigdigits;
pub mod canvas;
pub mod diagnostics;
pub mod hints;
pub mod history;
pub mod overview;
pub mod processes;
pub mod settings;
pub mod sparkline;

use crate::app::{App, Overlay, View, palette_matches};
use crate::theme::{BUILTIN_THEMES, Theme};
use hints::{help_sections, view_hints};
use ratatui::Frame;
use ratatui::layout::{Alignment, Constraint, Direction, Layout, Rect};
use ratatui::style::{Modifier, Style};
use ratatui::text::{Line, Span};
use ratatui::widgets::{Block, BorderType, Borders, Clear, Paragraph};

const MIN_WIDTH: u16 = 40;
const MIN_HEIGHT: u16 = 10;

pub fn render(f: &mut Frame, app: &App) {
    let area = f.area();
    if area.width < MIN_WIDTH || area.height < MIN_HEIGHT {
        render_too_small(f, app, area);
        return;
    }

    let header_height = if area.height >= 22 { 2 } else { 1 };
    let chunks = Layout::default()
        .direction(Direction::Vertical)
        .constraints([
            Constraint::Length(header_height),
            Constraint::Min(6),
            Constraint::Length(1),
        ])
        .split(area);

    render_header(f, app, chunks[0], header_height);
    match app.view {
        View::Overview => overview::render(f, app, chunks[1]),
        View::Processes => processes::render(f, app, chunks[1]),
        View::Diagnostics => diagnostics::render(f, app, chunks[1]),
        View::History => history::render(f, app, chunks[1]),
        View::Settings => settings::render(f, app, chunks[1]),
    }
    render_footer(f, app, chunks[2]);

    match app.overlay {
        Overlay::None => {}
        Overlay::Help => render_help_overlay(f, app, area),
        Overlay::CommandPalette => render_palette_overlay(f, app, area),
        Overlay::ThemePicker => render_theme_overlay(f, app, area),
    }
}

fn render_too_small(f: &mut Frame, app: &App, area: Rect) {
    let t = &app.theme;
    let text = vec![
        Line::from(Span::styled(
            "terminal too small",
            Style::default()
                .fg(t.text_bright)
                .add_modifier(Modifier::BOLD),
        )),
        Line::from(""),
        Line::from(Span::styled(
            format!("flow needs {MIN_WIDTH} × {MIN_HEIGHT}"),
            Style::default().fg(t.text_muted),
        )),
        Line::from(Span::styled(
            format!("current size {} × {}", area.width, area.height),
            Style::default().fg(t.text_dim),
        )),
        Line::from(""),
        Line::from(Span::styled(
            "press q or ctrl-c to quit",
            Style::default().fg(t.accent),
        )),
    ];
    let block = Block::default()
        .borders(Borders::ALL)
        .border_type(BorderType::Rounded)
        .border_style(Style::default().fg(t.border()));
    let inner = block.inner(area);
    f.render_widget(block, area);
    f.render_widget(Paragraph::new(text).alignment(Alignment::Center), inner);
}

fn render_header(f: &mut Frame, app: &App, area: Rect, height: u16) {
    let t = &app.theme;
    if height >= 2 {
        let rows = Layout::default()
            .direction(Direction::Vertical)
            .constraints([Constraint::Length(1), Constraint::Length(1)])
            .split(area);
        render_status_line(f, app, rows[0]);
        render_tab_line(f, app, rows[1], true);
    } else {
        render_tab_line(f, app, area, false);
    }
    let _ = t;
}

fn render_status_line(f: &mut Frame, app: &App, area: Rect) {
    let t = &app.theme;
    let sep = Span::styled("  ·  ", Style::default().fg(t.text_dim));

    let mut left = vec![
        Span::styled(
            " ◈ flow",
            Style::default().fg(t.accent).add_modifier(Modifier::BOLD),
        ),
        Span::styled(
            format!("  v{}", env!("CARGO_PKG_VERSION")),
            Style::default().fg(t.text_dim),
        ),
        sep.clone(),
        Span::styled(
            "● ",
            Style::default().fg(if app.paused { t.warn } else { t.good }),
        ),
        Span::styled(&app.latest.interface, Style::default().fg(t.text_soft)),
    ];

    if let Some(target) = app.targets.first()
        && let Some(ms) = target.last_ms
    {
        left.push(sep.clone());
        left.push(Span::styled(
            format!("{ms:.0}ms"),
            Style::default().fg(latency_color(t, ms)),
        ));
    }

    if app.paused {
        left.push(Span::styled(
            "   ▮ paused",
            Style::default().fg(t.warn).add_modifier(Modifier::BOLD),
        ));
    }

    let right = vec![
        Span::styled(
            if app.config.bits { "bits" } else { "bytes" },
            Style::default().fg(t.text_muted),
        ),
        Span::styled(" · ", Style::default().fg(t.text_dim)),
        Span::styled(
            if app.config.ui.iec { "iec" } else { "si" },
            Style::default().fg(t.text_muted),
        ),
        Span::styled(" · ", Style::default().fg(t.text_dim)),
        Span::styled(app.window.label(), Style::default().fg(t.text_muted)),
        Span::styled(" · ", Style::default().fg(t.text_dim)),
        Span::styled(&app.config.refresh, Style::default().fg(t.text_dim)),
    ];

    let right_width = spans_width(&right) as u16;
    if area.width > right_width + 24 {
        let cols = Layout::default()
            .direction(Direction::Horizontal)
            .constraints([Constraint::Min(20), Constraint::Length(right_width + 1)])
            .split(area);
        f.render_widget(Paragraph::new(Line::from(left)), cols[0]);
        f.render_widget(
            Paragraph::new(Line::from(right)).alignment(Alignment::Right),
            cols[1],
        );
    } else {
        f.render_widget(Paragraph::new(Line::from(left)), area);
    }
}

fn render_tab_line(f: &mut Frame, app: &App, area: Rect, show_hint: bool) {
    let t = &app.theme;

    // Build centered tab pills
    let mut spans: Vec<Span> = vec![Span::raw(" ")];
    for (i, view) in View::all().iter().enumerate() {
        if i > 0 {
            spans.push(Span::styled("  ", Style::default()));
        }
        let active = *view == app.view;
        let label = format!(" {} {} ", view.index(), view.title());
        if active {
            spans.push(Span::styled(
                label,
                Style::default()
                    .fg(t.accent)
                    .add_modifier(Modifier::BOLD | Modifier::UNDERLINED),
            ));
        } else {
            spans.push(Span::styled(label, Style::default().fg(t.text_dim)));
        }
    }

    let hint = vec![
        Span::styled("? ", Style::default().fg(t.accent)),
        Span::styled("help", Style::default().fg(t.text_dim)),
        Span::styled("  / ", Style::default().fg(t.accent)),
        Span::styled("cmd ", Style::default().fg(t.text_dim)),
    ];
    let hint_width = spans_width(&hint) as u16;

    if show_hint && area.width > hint_width + 50 {
        let cols = Layout::default()
            .direction(Direction::Horizontal)
            .constraints([Constraint::Min(40), Constraint::Length(hint_width + 1)])
            .split(area);
        f.render_widget(Paragraph::new(Line::from(spans)), cols[0]);
        f.render_widget(
            Paragraph::new(Line::from(hint)).alignment(Alignment::Right),
            cols[1],
        );
    } else {
        f.render_widget(Paragraph::new(Line::from(spans)), area);
    }
}

fn render_footer(f: &mut Frame, app: &App, area: Rect) {
    let t = &app.theme;
    let hints = view_hints(app.view, app.proc_searching);

    let mut left: Vec<Span> = Vec::new();
    for (i, h) in hints.iter().enumerate() {
        if i > 0 {
            left.push(Span::styled("  ·  ", Style::default().fg(t.text_dim)));
        }
        left.push(Span::styled(
            h.keys,
            Style::default()
                .fg(t.text_soft)
                .add_modifier(Modifier::BOLD),
        ));
        left.push(Span::styled(
            format!(" {}", h.desc),
            Style::default().fg(t.text_dim),
        ));
    }

    let right = if let Some((ref msg, _)) = app.toast {
        Line::from(Span::styled(
            format!("{msg} "),
            Style::default().fg(t.accent).add_modifier(Modifier::BOLD),
        ))
    } else {
        Line::from(Span::styled(
            format!(
                "{} · {} ",
                if app.paused { "paused" } else { "live" },
                app.window.label()
            ),
            Style::default().fg(t.text_dim),
        ))
    };

    let right_width = line_width(&right) as u16;
    if area.width > right_width + 40 {
        let cols = Layout::default()
            .direction(Direction::Horizontal)
            .constraints([Constraint::Min(30), Constraint::Length(right_width)])
            .split(area);
        f.render_widget(Paragraph::new(Line::from(left)), cols[0]);
        f.render_widget(Paragraph::new(right).alignment(Alignment::Right), cols[1]);
    } else {
        f.render_widget(Paragraph::new(Line::from(left)), area);
    }
}

fn modal_rect(area: Rect, width: u16, height: u16) -> Rect {
    let w = width.min(area.width.saturating_sub(4)).max(20);
    let h = height.min(area.height.saturating_sub(2)).max(6);
    Rect {
        x: area.x + (area.width - w) / 2,
        y: area.y + (area.height - h) / 2,
        width: w,
        height: h,
    }
}

fn modal_block<'a>(theme: &Theme, title: &'a str) -> Block<'a> {
    Block::default()
        .borders(Borders::ALL)
        .border_type(BorderType::Rounded)
        .border_style(Style::default().fg(theme.border()))
        .title(Span::styled(
            format!(" {title} "),
            Style::default()
                .fg(theme.accent)
                .add_modifier(Modifier::BOLD),
        ))
}

fn render_help_overlay(f: &mut Frame, app: &App, area: Rect) {
    let t = &app.theme;
    let popup = modal_rect(area, 78, 22);
    f.render_widget(Clear, popup);
    let block = modal_block(t, "keyboard");
    let inner = block.inner(popup);
    f.render_widget(block, popup);

    let sections = help_sections();
    let two_cols = inner.width >= 66;
    if two_cols {
        let cols = Layout::default()
            .direction(Direction::Horizontal)
            .constraints([Constraint::Percentage(50), Constraint::Percentage(50)])
            .split(inner);

        let mut left_lines: Vec<Line> = Vec::new();
        let mut right_lines: Vec<Line> = Vec::new();
        let mut left_count = 0usize;
        let mut right_count = 0usize;
        for (title, hints) in sections {
            let mut block: Vec<Line> = Vec::new();
            block.push(Line::from(Span::styled(
                *title,
                Style::default().fg(t.accent).add_modifier(Modifier::BOLD),
            )));
            for h in *hints {
                block.push(hint_line(t, h.keys, h.desc));
            }
            block.push(Line::from(""));
            if left_count <= right_count {
                left_count += block.len();
                left_lines.extend(block);
            } else {
                right_count += block.len();
                right_lines.extend(block);
            }
        }
        f.render_widget(Paragraph::new(left_lines), cols[0]);
        f.render_widget(Paragraph::new(right_lines), cols[1]);
    } else {
        let mut lines: Vec<Line> = Vec::new();
        for (title, hints) in sections {
            if !lines.is_empty() {
                lines.push(Line::from(""));
            }
            lines.push(Line::from(Span::styled(
                *title,
                Style::default().fg(t.accent).add_modifier(Modifier::BOLD),
            )));
            for h in *hints {
                lines.push(hint_line(t, h.keys, h.desc));
            }
        }
        f.render_widget(Paragraph::new(lines), inner);
    }
}

fn hint_line<'a>(t: &Theme, keys: &'a str, desc: &'a str) -> Line<'a> {
    Line::from(vec![
        Span::styled(
            format!("  {keys:<14}"),
            Style::default()
                .fg(t.text_soft)
                .add_modifier(Modifier::BOLD),
        ),
        Span::styled(desc, Style::default().fg(t.text_muted)),
    ])
}

fn render_palette_overlay(f: &mut Frame, app: &App, area: Rect) {
    let t = &app.theme;
    let popup = modal_rect(area, 64, 20);
    f.render_widget(Clear, popup);
    let block = modal_block(t, "commands");
    let inner = block.inner(popup);
    f.render_widget(block, popup);

    if inner.height < 4 || inner.width < 10 {
        return;
    }

    let input_area = Rect {
        x: inner.x,
        y: inner.y,
        width: inner.width,
        height: 1,
    };
    let rule_area = Rect {
        x: inner.x,
        y: inner.y + 1,
        width: inner.width,
        height: 1,
    };
    let list_area = Rect {
        x: inner.x,
        y: inner.y + 2,
        width: inner.width,
        height: inner.height.saturating_sub(3),
    };
    let footer_area = Rect {
        x: inner.x,
        y: inner.bottom() - 1,
        width: inner.width,
        height: 1,
    };

    let input = Line::from(vec![
        Span::styled(
            "❯ ",
            Style::default().fg(t.accent).add_modifier(Modifier::BOLD),
        ),
        Span::styled(&app.palette_query, Style::default().fg(t.text_bright)),
        Span::styled("▏", Style::default().fg(t.accent)),
    ]);
    f.render_widget(Paragraph::new(input), input_area);
    f.render_widget(
        Paragraph::new(Line::from(Span::styled(
            "─".repeat(rule_area.width as usize),
            Style::default().fg(t.border()),
        ))),
        rule_area,
    );

    let matches = palette_matches(&app.palette_query);
    if matches.is_empty() {
        f.render_widget(
            Paragraph::new(Line::from(Span::styled(
                format!("  no commands match \"{}\"", app.palette_query),
                Style::default().fg(t.text_dim),
            ))),
            list_area,
        );
    } else {
        let visible = list_area.height as usize;
        let offset = app
            .palette_selected
            .saturating_sub(visible.saturating_sub(1));
        for (row, item) in matches.iter().skip(offset).take(visible).enumerate() {
            let index = offset + row;
            let selected = index == app.palette_selected;
            let marker = if selected { "▌ " } else { "  " };
            let marker_style = if selected {
                Style::default().fg(t.accent)
            } else {
                Style::default().fg(t.text_dim)
            };
            let label_style = if selected {
                Style::default()
                    .fg(t.text_bright)
                    .add_modifier(Modifier::BOLD)
            } else {
                Style::default().fg(t.text_soft)
            };
            let hint = item.hint;
            let label_width = item.label.chars().count() + 2;
            let hint_width = hint.chars().count();
            let pad = (list_area.width as usize)
                .saturating_sub(label_width + hint_width + 1)
                .max(1);
            let line = Line::from(vec![
                Span::styled(marker, marker_style),
                Span::styled(item.label, label_style),
                Span::raw(" ".repeat(pad)),
                Span::styled(hint, Style::default().fg(t.text_dim)),
            ]);
            let rect = Rect {
                x: list_area.x,
                y: list_area.y + row as u16,
                width: list_area.width,
                height: 1,
            };
            let style = if selected {
                Style::default().bg(t.selection())
            } else {
                Style::default()
            };
            f.render_widget(Paragraph::new(line).style(style), rect);
        }
    }

    let footer = Line::from(vec![
        Span::styled("↑↓", Style::default().fg(t.text_soft)),
        Span::styled(" move   ", Style::default().fg(t.text_dim)),
        Span::styled("enter", Style::default().fg(t.text_soft)),
        Span::styled(" run   ", Style::default().fg(t.text_dim)),
        Span::styled("esc", Style::default().fg(t.text_soft)),
        Span::styled(" close", Style::default().fg(t.text_dim)),
    ]);
    f.render_widget(Paragraph::new(footer), footer_area);
}

fn render_theme_overlay(f: &mut Frame, app: &App, area: Rect) {
    let t = &app.theme;
    let popup = modal_rect(area, 54, (BUILTIN_THEMES.len() + 6) as u16);
    f.render_widget(Clear, popup);
    let block = modal_block(t, "themes");
    let inner = block.inner(popup);
    f.render_widget(block, popup);

    if inner.height < 4 {
        return;
    }

    let list_area = Rect {
        x: inner.x,
        y: inner.y,
        width: inner.width,
        height: inner.height.saturating_sub(2),
    };
    let footer_area = Rect {
        x: inner.x,
        y: inner.bottom() - 1,
        width: inner.width,
        height: 1,
    };

    let visible = list_area.height as usize;
    let offset = app.theme_selected.saturating_sub(visible.saturating_sub(1));
    for (row, (index, name)) in BUILTIN_THEMES
        .iter()
        .enumerate()
        .skip(offset)
        .take(visible)
        .enumerate()
    {
        let selected = index == app.theme_selected;
        let active = *name == app.config.theme;
        let preview = Theme::by_name(name, false);
        let mut spans = vec![
            Span::styled(
                if selected { "▌ " } else { "  " },
                Style::default().fg(if selected { t.accent } else { t.text_dim }),
            ),
            Span::styled(
                if active { "● " } else { "  " },
                Style::default().fg(t.accent),
            ),
        ];
        for step in 0..5 {
            let tt = step as f64 / 4.0;
            spans.push(Span::styled(
                "██",
                Style::default().fg(preview.download_color(tt)),
            ));
        }
        spans.push(Span::styled("  ", Style::default()));
        spans.push(Span::styled(
            *name,
            if selected {
                Style::default()
                    .fg(t.text_bright)
                    .add_modifier(Modifier::BOLD)
            } else {
                Style::default().fg(t.text_soft)
            },
        ));
        let rect = Rect {
            x: list_area.x,
            y: list_area.y + row as u16,
            width: list_area.width,
            height: 1,
        };
        let style = if selected {
            Style::default().bg(t.selection())
        } else {
            Style::default()
        };
        f.render_widget(Paragraph::new(Line::from(spans)).style(style), rect);
    }

    let footer = Line::from(vec![
        Span::styled("↑↓", Style::default().fg(t.text_soft)),
        Span::styled(" preview   ", Style::default().fg(t.text_dim)),
        Span::styled("enter", Style::default().fg(t.text_soft)),
        Span::styled(" apply   ", Style::default().fg(t.text_dim)),
        Span::styled("esc", Style::default().fg(t.text_soft)),
        Span::styled(" cancel", Style::default().fg(t.text_dim)),
    ]);
    f.render_widget(Paragraph::new(footer), footer_area);
}

fn latency_color(t: &Theme, ms: f64) -> ratatui::style::Color {
    if ms >= 150.0 {
        t.bad
    } else if ms >= 60.0 {
        t.warn
    } else {
        t.good
    }
}

fn spans_width(spans: &[Span]) -> usize {
    spans.iter().map(|s| s.content.chars().count()).sum()
}

fn line_width(line: &Line) -> usize {
    line.spans.iter().map(|s| s.content.chars().count()).sum()
}
