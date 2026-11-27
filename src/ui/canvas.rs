use crate::theme::Theme;
use ratatui::buffer::Buffer;
use ratatui::layout::Rect;
use ratatui::style::Style;
use ratatui::widgets::Widget;

pub fn catmull_rom(samples: &[f64], t: f64) -> f64 {
    let n = samples.len();
    if n == 0 {
        return 0.0;
    }
    if n == 1 || t <= 0.0 {
        return samples[0];
    }
    if t >= (n - 1) as f64 {
        return samples[n - 1];
    }

    let i = t.floor() as usize;
    let u = t - i as f64;

    let p0 = samples[i.saturating_sub(1)];
    let p1 = samples[i];
    let p2 = samples[(i + 1).min(n - 1)];
    let p3 = samples[(i + 2).min(n - 1)];

    let val = 0.5
        * ((2.0 * p1)
            + (-p0 + p2) * u
            + (2.0 * p0 - 5.0 * p1 + 4.0 * p2 - p3) * u * u
            + (-p0 + 3.0 * p1 - 3.0 * p2 + p3) * u * u * u);

    val.clamp(0.0, 1.0)
}

pub struct FlowBrailleWaveform<'a> {
    pub norm_down: &'a [f64],
    pub norm_up: &'a [f64],
    pub theme: &'a Theme,
    pub grid: bool,
}

impl<'a> Widget for FlowBrailleWaveform<'a> {
    fn render(self, area: Rect, buf: &mut Buffer) {
        if area.width < 4 || area.height < 3 {
            return;
        }

        let total_w = area.width as usize;
        let total_h = area.height as usize;
        let half_h = total_h / 2;

        let total_cols = total_w * 2;
        let down_rows = half_h * 4;
        let up_rows = (total_h.saturating_sub(half_h + 1)) * 4;

        // Render download half (top)
        if !self.norm_down.is_empty() && half_h > 0 {
            for col in 0..total_cols {
                let t = (col as f64 / (total_cols - 1) as f64) * (self.norm_down.len() - 1) as f64;
                let v = catmull_rom(self.norm_down, t);
                let fill_dots = (v * down_rows as f64).round() as usize;

                for row in 0..fill_dots.min(down_rows) {
                    let dot_y = (down_rows - 1) - row;
                    let cy = dot_y / 4;
                    let dy = dot_y % 4;
                    let cx = col / 2;
                    let dx = col % 2;

                    let mask: u8 = match (dx, dy) {
                        (0, 0) => 0x01,
                        (0, 1) => 0x02,
                        (0, 2) => 0x04,
                        (0, 3) => 0x40,
                        (1, 0) => 0x08,
                        (1, 1) => 0x10,
                        (1, 2) => 0x20,
                        _ => 0x80,
                    };

                    let cell_x = area.x + cx as u16;
                    let cell_y = area.y + cy as u16;

                    if let Some(cell) = buf.cell_mut((cell_x, cell_y)) {
                        let cur_code = cell.symbol().chars().next().map(|c| c as u32).unwrap_or(0);
                        let base = if (0x2800..=0x28FF).contains(&cur_code) {
                            (cur_code - 0x2800) as u8
                        } else {
                            0
                        };
                        let new_ch = char::from_u32(0x2800 + (base | mask) as u32).unwrap_or(' ');
                        cell.set_char(new_ch);

                        // Row-based smooth gradient: axis (dim) to top (bright)
                        let frac = (half_h - 1 - cy) as f64 / (half_h - 1).max(1) as f64;
                        let color = self.theme.download_color(0.2 + 0.8 * frac);
                        cell.set_style(Style::default().fg(color));
                    }
                }
            }
        }

        // Center Axis row: faint ┈ axis
        let axis_y = area.y + half_h as u16;
        for x in area.x..area.right() {
            if let Some(cell) = buf.cell_mut((x, axis_y)) {
                cell.set_char('┈');
                cell.set_style(Style::default().fg(self.theme.text_dim));
            }
        }

        // Render upload half (bottom)
        if !self.norm_up.is_empty() && up_rows > 0 {
            for col in 0..total_cols {
                let t = (col as f64 / (total_cols - 1) as f64) * (self.norm_up.len() - 1) as f64;
                let v = catmull_rom(self.norm_up, t);
                let fill_dots = (v * up_rows as f64).round() as usize;

                for row in 0..fill_dots.min(up_rows) {
                    let cy = row / 4;
                    let dy = row % 4;
                    let cx = col / 2;
                    let dx = col % 2;

                    let mask: u8 = match (dx, dy) {
                        (0, 0) => 0x01,
                        (0, 1) => 0x02,
                        (0, 2) => 0x04,
                        (0, 3) => 0x40,
                        (1, 0) => 0x08,
                        (1, 1) => 0x10,
                        (1, 2) => 0x20,
                        _ => 0x80,
                    };

                    let cell_x = area.x + cx as u16;
                    let cell_y = axis_y + 1 + cy as u16;

                    if cell_y < area.bottom()
                        && let Some(cell) = buf.cell_mut((cell_x, cell_y))
                    {
                        let cur_code = cell.symbol().chars().next().map(|c| c as u32).unwrap_or(0);
                        let base = if (0x2800..=0x28FF).contains(&cur_code) {
                            (cur_code - 0x2800) as u8
                        } else {
                            0
                        };
                        let new_ch = char::from_u32(0x2800 + (base | mask) as u32).unwrap_or(' ');
                        cell.set_char(new_ch);

                        // Row-based smooth gradient: axis (dim) to bottom (bright)
                        let max_cy = (up_rows / 4).max(1);
                        let frac = cy as f64 / max_cy as f64;
                        let color = self.theme.upload_color(0.2 + 0.8 * frac);
                        cell.set_style(Style::default().fg(color));
                    }
                }
            }
        }

        // Faint midpoint gridlines
        if self.grid && half_h >= 2 {
            let g1 = area.y + (half_h / 2) as u16;
            for x in (area.x..area.right()).step_by(2) {
                if let Some(cell) = buf.cell_mut((x, g1))
                    && cell.symbol() == " "
                {
                    cell.set_char('·');
                    cell.set_style(Style::default().fg(self.theme.border));
                }
            }
        }
    }
}
