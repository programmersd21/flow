use crate::app::App;
use crate::network::processes::ProcessSort;
use crate::theme::Theme;
use ratatui::Frame;
use ratatui::layout::{Alignment, Constraint, Direction, Layout, Rect};
use ratatui::style::{Modifier, Style};
use ratatui::text::{Line, Span};
use ratatui::widgets::{Block, BorderType, Borders, Cell, Paragraph, Row, Table};

pub fn render(f: &mut Frame, app: &App, area: Rect) {
    let t = &app.theme;
    let chunks = Layout::default()
        .direction(Direction::Vertical)
        .constraints([Constraint::Length(1), Constraint::Min(4)])
        .split(area);

    let visible = app.visible_connections();
    render_filter_bar(f, app, chunks[0], visible.len());

    let table_area = chunks[1];
    let block = Block::default()
        .borders(Borders::ALL)
        .border_type(BorderType::Rounded)
        .border_style(Style::default().fg(t.border()))
        .title(Span::styled(
            format!(" sockets · {} ", visible.len()),
            Style::default().fg(t.text_soft),
        ));
    let inner = block.inner(table_area);

    if app.connections.is_empty() {
        f.render_widget(block, table_area);
        render_empty(
            f,
            app,
            inner,
            "no active sockets found",
            "listening ports and connections will appear here",
        );
        return;
    }
    if visible.is_empty() {
        f.render_widget(block, table_area);
        render_empty(
            f,
            app,
            inner,
            &format!("no matches for \"{}\"", app.proc_filter),
            "esc clears the filter",
        );
        return;
    }

    let wide = table_area.width >= 92;
    let medium = table_area.width >= 72;

    let mut widths = vec![
        Constraint::Length(2),
        Constraint::Length(7),
        Constraint::Min(14),
        Constraint::Length(6),
        Constraint::Percentage(24),
    ];
    if medium {
        widths.push(Constraint::Percentage(24));
    }
    if wide {
        widths.push(Constraint::Length(13));
    }

    let mut header_cells = vec![
        Cell::from(""),
        Cell::from(sort_header("pid", ProcessSort::Pid, app.proc_sort)),
        Cell::from(sort_header("process", ProcessSort::Name, app.proc_sort)),
        Cell::from(sort_header("proto", ProcessSort::Protocol, app.proc_sort)),
        Cell::from("local"),
    ];
    if medium {
        header_cells.push(Cell::from("remote"));
    }
    if wide {
        header_cells.push(Cell::from(sort_header(
            "state",
            ProcessSort::State,
            app.proc_sort,
        )));
    }
    let header =
        Row::new(header_cells).style(Style::default().fg(t.text_dim).add_modifier(Modifier::BOLD));

    let data_rows = inner.height.saturating_sub(1) as usize;
    let offset = scroll_offset(app.proc_selected, data_rows.max(1));

    let rows: Vec<Row> = visible
        .iter()
        .enumerate()
        .skip(offset)
        .take(data_rows.max(1))
        .map(|(i, c)| {
            let selected = i == app.proc_selected;
            let marker = if selected { "▌" } else { " " };
            let base = if selected {
                Style::default()
                    .bg(t.selection())
                    .fg(t.text_bright)
                    .add_modifier(Modifier::BOLD)
            } else {
                Style::default().fg(t.text_secondary())
            };
            let pid = c.pid.map(|p| p.to_string()).unwrap_or_else(|| "—".into());
            let mut cells = vec![
                Cell::from(Span::styled(
                    marker,
                    Style::default().fg(if selected { t.accent } else { t.text_dim }),
                )),
                Cell::from(Span::styled(pid, Style::default().fg(t.text_dim))),
                Cell::from(Span::styled(c.process_name.clone(), base)),
                Cell::from(Span::styled(
                    c.protocol.clone(),
                    Style::default().fg(protocol_color(t, &c.protocol)),
                )),
                Cell::from(Span::styled(
                    c.local_addr.clone(),
                    Style::default().fg(t.text_muted),
                )),
            ];
            if medium {
                cells.push(Cell::from(Span::styled(
                    c.remote_addr.clone(),
                    Style::default().fg(t.text_muted),
                )));
            }
            if wide {
                cells.push(Cell::from(Span::styled(
                    c.state.clone(),
                    Style::default().fg(state_color(t, &c.state)),
                )));
            }
            Row::new(cells).style(base)
        })
        .collect();

    let table = Table::new(rows, widths)
        .header(header)
        .block(block)
        .column_spacing(1);
    f.render_widget(table, table_area);
}

fn render_filter_bar(f: &mut Frame, app: &App, area: Rect, count: usize) {
    let t = &app.theme;
    let left = if app.proc_searching {
        Line::from(vec![
            Span::styled(
                "❯ ",
                Style::default().fg(t.accent).add_modifier(Modifier::BOLD),
            ),
            Span::styled(&app.proc_filter, Style::default().fg(t.text_bright)),
            Span::styled("▏", Style::default().fg(t.accent)),
        ])
    } else if app.proc_filter.is_empty() {
        Line::from(vec![
            Span::styled("filter ", Style::default().fg(t.text_dim)),
            Span::styled("/", Style::default().fg(t.text_soft)),
            Span::styled("   sort ", Style::default().fg(t.text_dim)),
            Span::styled(app.proc_sort.label(), Style::default().fg(t.text_soft)),
            Span::styled("   s", Style::default().fg(t.text_soft)),
            Span::styled(" to change", Style::default().fg(t.text_dim)),
        ])
    } else {
        Line::from(vec![
            Span::styled("filter ", Style::default().fg(t.text_dim)),
            Span::styled(
                format!("'{}'", app.proc_filter),
                Style::default().fg(t.accent),
            ),
            Span::styled("   esc", Style::default().fg(t.text_soft)),
            Span::styled(" clear", Style::default().fg(t.text_dim)),
        ])
    };

    let tcp = app
        .connections
        .iter()
        .filter(|c| c.protocol.starts_with("TCP"))
        .count();
    let udp = app.connections.len().saturating_sub(tcp);
    let right = Line::from(vec![
        Span::styled("TCP ", Style::default().fg(t.text_dim)),
        Span::styled(tcp.to_string(), Style::default().fg(t.download_color(0.6))),
        Span::styled("   UDP ", Style::default().fg(t.text_dim)),
        Span::styled(udp.to_string(), Style::default().fg(t.upload_color(0.6))),
        Span::styled("   total ", Style::default().fg(t.text_dim)),
        Span::styled(count.to_string(), Style::default().fg(t.text_soft)),
    ]);

    let right_width = 34.min(area.width.saturating_sub(20));
    if area.width > 60 {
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

fn render_empty(f: &mut Frame, app: &App, area: Rect, title: &str, hint: &str) {
    let t = &app.theme;
    if area.height < 3 {
        return;
    }
    let lines = vec![
        Line::from(Span::styled(
            title.to_string(),
            Style::default().fg(t.text_muted),
        )),
        Line::from(Span::styled(
            hint.to_string(),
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

fn sort_header(label: &str, sort: ProcessSort, active: ProcessSort) -> String {
    if sort == active {
        format!("{label} ▾")
    } else {
        label.to_string()
    }
}

fn scroll_offset(selected: usize, visible: usize) -> usize {
    if visible == 0 || selected < visible {
        0
    } else {
        selected + 1 - visible
    }
}

fn protocol_color(t: &Theme, protocol: &str) -> ratatui::style::Color {
    if protocol.starts_with("TCP") {
        t.download_color(0.6)
    } else {
        t.upload_color(0.6)
    }
}

fn state_color(t: &Theme, state: &str) -> ratatui::style::Color {
    match state {
        "ESTABLISHED" => t.good,
        "LISTEN" => t.accent,
        "TIME_WAIT" | "CLOSE_WAIT" | "FIN_WAIT1" | "FIN_WAIT2" => t.warn,
        "SYN_SENT" | "SYN_RECV" => t.text_muted,
        _ => t.text_dim,
    }
}
