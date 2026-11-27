#[cfg(test)]
mod tests {
    use crate::app::{App, Overlay, View};
    use crate::config::Config;
    use crate::network::Sample;
    use crate::ui;
    use ratatui::Terminal;
    use ratatui::backend::TestBackend;

    const SIZES: &[(u16, u16)] = &[
        (40, 12),
        (60, 20),
        (80, 24),
        (100, 30),
        (120, 40),
        (160, 50),
    ];

    #[test]
    fn render_all_views_across_terminal_sizes() {
        let mut app = App::new(Config::default());
        for i in 0..30 {
            app.on_sample(Sample {
                timestamp_ms: i * 100,
                interface: "eth0".to_string(),
                down_bps: 1_500_000.0 + (i as f64 * 10_000.0),
                up_bps: 250_000.0 + (i as f64 * 5_000.0),
                rx_bytes_total: 1_000_000,
                tx_bytes_total: 500_000,
                rx_packets_sec: 120.0,
                tx_packets_sec: 45.0,
            });
        }

        for &(w, h) in SIZES {
            for &view in View::all() {
                app.view = view;
                let backend = TestBackend::new(w, h);
                let mut term = Terminal::new(backend).unwrap();
                term.draw(|f| ui::render(f, &app)).unwrap();
            }
        }
    }

    #[test]
    fn render_all_overlays_without_panic() {
        let mut app = App::new(Config::default());
        for overlay in [Overlay::Help, Overlay::CommandPalette, Overlay::ThemePicker] {
            app.overlay = overlay;
            let backend = TestBackend::new(80, 24);
            let mut term = Terminal::new(backend).unwrap();
            term.draw(|f| ui::render(f, &app)).unwrap();
        }
    }
}
