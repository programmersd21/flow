use ratatui::buffer::Buffer;
use ratatui::layout::Rect;
use ratatui::style::{Color, Style};
use ratatui::widgets::Widget;

#[allow(dead_code)]
const BLOCKS: [char; 8] = ['▁', '▂', '▃', '▄', '▅', '▆', '▇', '█'];

#[allow(dead_code)]
pub struct Sparkline<'a> {
    pub values: &'a [Option<f64>],
    pub color: Color,
    pub missing: Color,
}

impl Widget for Sparkline<'_> {
    fn render(self, area: Rect, buf: &mut Buffer) {
        if area.width == 0 || area.height == 0 || self.values.is_empty() {
            return;
        }
        let width = area.width as usize;
        let height = area.height as usize;
        let max = self
            .values
            .iter()
            .flatten()
            .copied()
            .fold(0.0_f64, f64::max)
            .max(0.0001);

        for x in 0..width {
            let idx = if width <= 1 {
                0
            } else {
                (x * (self.values.len() - 1)) / (width - 1)
            };
            let cx = area.x + x as u16;
            match self.values[idx] {
                None => {
                    if let Some(cell) = buf.cell_mut((cx, area.bottom() - 1)) {
                        cell.set_char('·');
                        cell.set_style(Style::default().fg(self.missing));
                    }
                }
                Some(value) => {
                    let frac = (value / max).clamp(0.0, 1.0);
                    let eighths = (frac * (height * 8) as f64).round() as usize;
                    for row in 0..height {
                        let from_bottom = height - 1 - row;
                        let filled = eighths.saturating_sub(from_bottom * 8).min(8);
                        if filled == 0 {
                            break;
                        }
                        let glyph = if filled >= 8 {
                            '█'
                        } else {
                            BLOCKS[filled - 1]
                        };
                        if let Some(cell) = buf.cell_mut((cx, area.y + row as u16)) {
                            cell.set_char(glyph);
                            cell.set_style(Style::default().fg(self.color));
                        }
                    }
                }
            }
        }
    }
}
