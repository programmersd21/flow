use ratatui::style::Color;

#[derive(Debug, Clone, Copy)]
pub struct Theme {
    pub name: &'static str,
    pub text_dim: Color,
    pub text_muted: Color,
    pub text_soft: Color,
    #[allow(dead_code)]
    pub text_base: Color,
    pub text_bright: Color,
    pub border: Color,
    pub accent: Color,
    pub download_stops: [[u8; 3]; 5],
    pub upload_stops: [[u8; 3]; 5],
    pub good: Color,
    pub warn: Color,
    pub bad: Color,
}

impl Theme {
    // Compatibility aliases with secondary views
    #[allow(dead_code)]
    pub fn bg(&self) -> Color {
        Color::Reset
    }
    #[allow(dead_code)]
    pub fn surface(&self) -> Color {
        self.border
    }
    #[allow(dead_code)]
    pub fn text(&self) -> Color {
        self.text_base
    }
    pub fn text_secondary(&self) -> Color {
        self.text_soft
    }
    #[allow(dead_code)]
    pub fn muted(&self) -> Color {
        self.text_muted
    }
    pub fn border(&self) -> Color {
        self.border
    }
    #[allow(dead_code)]
    pub fn focus(&self) -> Color {
        self.accent
    }
    pub fn selection(&self) -> Color {
        self.border
    }
    #[allow(dead_code)]
    pub fn download(&self) -> Color {
        self.download_color(0.8)
    }
    #[allow(dead_code)]
    pub fn upload(&self) -> Color {
        self.upload_color(0.8)
    }
    #[allow(dead_code)]
    pub fn success(&self) -> Color {
        self.good
    }
    #[allow(dead_code)]
    pub fn warning(&self) -> Color {
        self.warn
    }
    #[allow(dead_code)]
    pub fn error(&self) -> Color {
        self.bad
    }
    #[allow(dead_code)]
    pub fn graph_grid(&self) -> Color {
        self.border
    }
    #[allow(dead_code)]
    pub fn graph_axis(&self) -> Color {
        self.text_dim
    }
}

pub const THEMES: &[Theme] = &[
    Theme {
        name: "default",
        text_dim: Color::Rgb(0x64, 0x74, 0x8b),
        text_muted: Color::Rgb(0x94, 0xa3, 0xb8),
        text_soft: Color::Rgb(0xcb, 0xd5, 0xe1),
        text_base: Color::Rgb(0xf1, 0xf5, 0xf9),
        text_bright: Color::Rgb(0xf8, 0xfa, 0xfc),
        border: Color::Rgb(0x33, 0x41, 0x55),
        accent: Color::Rgb(0x81, 0x8c, 0xf8),
        download_stops: [
            [0x3b, 0x82, 0xf6],
            [0x60, 0xa5, 0xfa],
            [0x93, 0xc5, 0xfd],
            [0xa5, 0xf3, 0xfc],
            [0xe0, 0xf2, 0xfe],
        ],
        upload_stops: [
            [0x10, 0xb9, 0x81],
            [0x34, 0xd3, 0x99],
            [0x6e, 0xe7, 0xb7],
            [0xfd, 0xe0, 0x47],
            [0xfe, 0xf9, 0xc3],
        ],
        good: Color::Rgb(0x10, 0xb9, 0x81),
        warn: Color::Rgb(0xf5, 0x9e, 0x0b),
        bad: Color::Rgb(0xef, 0x44, 0x44),
    },
    Theme {
        name: "linear",
        text_dim: Color::Rgb(0x6b, 0x72, 0x80),
        text_muted: Color::Rgb(0x9c, 0xa3, 0xaf),
        text_soft: Color::Rgb(0xd1, 0xd5, 0xdb),
        text_base: Color::Rgb(0xe5, 0xe7, 0xeb),
        text_bright: Color::Rgb(0xfa, 0xfa, 0xfb),
        border: Color::Rgb(0x26, 0x2a, 0x33),
        accent: Color::Rgb(0x81, 0x8c, 0xf8),
        download_stops: [
            [0x63, 0x66, 0xf1],
            [0x81, 0x8c, 0xf8],
            [0x60, 0xa5, 0xfa],
            [0x38, 0xbd, 0xf8],
            [0xa5, 0xf3, 0xfc],
        ],
        upload_stops: [
            [0x14, 0xb8, 0xa6],
            [0x2d, 0xd4, 0xbf],
            [0x34, 0xd3, 0x99],
            [0x6e, 0xe7, 0xb7],
            [0xd9, 0xf9, 0x9a],
        ],
        good: Color::Rgb(0x34, 0xd3, 0x99),
        warn: Color::Rgb(0xfb, 0xbf, 0x24),
        bad: Color::Rgb(0xf8, 0x71, 0x71),
    },
    Theme {
        name: "nord",
        text_dim: Color::Rgb(0x9f, 0xb3, 0xcc),
        text_muted: Color::Rgb(0xc6, 0xd3, 0xe2),
        text_soft: Color::Rgb(0xd8, 0xde, 0xe9),
        text_base: Color::Rgb(0xe5, 0xe9, 0xf0),
        text_bright: Color::Rgb(0xec, 0xef, 0xf4),
        border: Color::Rgb(0x3b, 0x42, 0x52),
        accent: Color::Rgb(0x88, 0xc0, 0xd0),
        download_stops: [
            [0x5e, 0x81, 0xac],
            [0x81, 0xa1, 0xc1],
            [0x88, 0xc0, 0xd0],
            [0x8f, 0xbc, 0xbb],
            [0xff, 0xff, 0xff],
        ],
        upload_stops: [
            [0xa3, 0xbe, 0x8c],
            [0xeb, 0xcb, 0x8b],
            [0xd0, 0x87, 0x70],
            [0xbf, 0x61, 0x6a],
            [0xff, 0xff, 0xff],
        ],
        good: Color::Rgb(0xa3, 0xbe, 0x8c),
        warn: Color::Rgb(0xeb, 0xcb, 0x8b),
        bad: Color::Rgb(0xbf, 0x61, 0x6a),
    },
    Theme {
        name: "dracula",
        text_dim: Color::Rgb(0x8b, 0xe9, 0xfd),
        text_muted: Color::Rgb(0xbd, 0x93, 0xf9),
        text_soft: Color::Rgb(0xf8, 0xf8, 0xf2),
        text_base: Color::Rgb(0xf8, 0xf8, 0xf2),
        text_bright: Color::Rgb(0xf1, 0xfa, 0x8c),
        border: Color::Rgb(0x44, 0x47, 0x5a),
        accent: Color::Rgb(0xff, 0x79, 0xc6),
        download_stops: [
            [0xbd, 0x93, 0xf9],
            [0x8b, 0xe9, 0xfd],
            [0x50, 0xfa, 0x7b],
            [0xf1, 0xfa, 0x8c],
            [0xff, 0xff, 0xff],
        ],
        upload_stops: [
            [0xff, 0x79, 0xc6],
            [0xff, 0xb8, 0x6c],
            [0xff, 0x55, 0x55],
            [0xbd, 0x93, 0xf9],
            [0xff, 0xff, 0xff],
        ],
        good: Color::Rgb(0x50, 0xfa, 0x7b),
        warn: Color::Rgb(0xf1, 0xfa, 0x8c),
        bad: Color::Rgb(0xff, 0x55, 0x55),
    },
    Theme {
        name: "gruvbox",
        text_dim: Color::Rgb(0xb5, 0xa2, 0x8c),
        text_muted: Color::Rgb(0xd4, 0xc5, 0xa8),
        text_soft: Color::Rgb(0xeb, 0xdb, 0xb2),
        text_base: Color::Rgb(0xeb, 0xdb, 0xb2),
        text_bright: Color::Rgb(0xfa, 0xbd, 0x2f),
        border: Color::Rgb(0x3c, 0x38, 0x36),
        accent: Color::Rgb(0xfe, 0x80, 0x19),
        download_stops: [
            [0x45, 0x85, 0x88],
            [0x83, 0xa5, 0x98],
            [0x8e, 0xc0, 0x7c],
            [0xeb, 0xdb, 0xb2],
            [0xff, 0xff, 0xff],
        ],
        upload_stops: [
            [0x98, 0x97, 0x1a],
            [0xb8, 0xbb, 0x26],
            [0xd7, 0x99, 0x21],
            [0xfe, 0x80, 0x19],
            [0xff, 0xff, 0xff],
        ],
        good: Color::Rgb(0xb8, 0xbb, 0x26),
        warn: Color::Rgb(0xfa, 0xbd, 0x2f),
        bad: Color::Rgb(0xfb, 0x49, 0x34),
    },
    Theme {
        name: "forest",
        text_dim: Color::Rgb(0x34, 0xd3, 0x99),
        text_muted: Color::Rgb(0x6e, 0xe7, 0xb7),
        text_soft: Color::Rgb(0x86, 0xef, 0xac),
        text_base: Color::Rgb(0xdc, 0xfc, 0xe7),
        text_bright: Color::Rgb(0xf0, 0xfd, 0xf4),
        border: Color::Rgb(0x27, 0x27, 0x2a),
        accent: Color::Rgb(0x4a, 0xde, 0x80),
        download_stops: [
            [0x0d, 0x94, 0x88],
            [0x14, 0xb8, 0xa6],
            [0x2d, 0xd4, 0xbf],
            [0xa7, 0xf3, 0xd0],
            [0xff, 0xff, 0xff],
        ],
        upload_stops: [
            [0x16, 0xa3, 0x4a],
            [0x22, 0xc5, 0x5e],
            [0x4a, 0xde, 0x80],
            [0x86, 0xef, 0xac],
            [0xff, 0xff, 0xff],
        ],
        good: Color::Rgb(0x22, 0xc5, 0x5e),
        warn: Color::Rgb(0xfa, 0xcc, 0x15),
        bad: Color::Rgb(0xef, 0x44, 0x44),
    },
    Theme {
        name: "monochrome",
        text_dim: Color::Rgb(0x80, 0x80, 0x80),
        text_muted: Color::Rgb(0x98, 0x98, 0x98),
        text_soft: Color::Rgb(0xa3, 0xa3, 0xa3),
        text_base: Color::Rgb(0xe5, 0xe5, 0xe5),
        text_bright: Color::Rgb(0xff, 0xff, 0xff),
        border: Color::Rgb(0x40, 0x40, 0x40),
        accent: Color::Rgb(0xa3, 0xa3, 0xa3),
        download_stops: [
            [0xff, 0xff, 0xff],
            [0xe5, 0xe5, 0xe5],
            [0xd4, 0xd4, 0xd4],
            [0xa3, 0xa3, 0xa3],
            [0xff, 0xff, 0xff],
        ],
        upload_stops: [
            [0x73, 0x73, 0x73],
            [0x8a, 0x8a, 0x8a],
            [0xa3, 0xa3, 0xa3],
            [0xd4, 0xd4, 0xd4],
            [0xff, 0xff, 0xff],
        ],
        good: Color::Rgb(0xd4, 0xd4, 0xd4),
        warn: Color::Rgb(0xa3, 0xa3, 0xa3),
        bad: Color::Rgb(0x73, 0x73, 0x73),
    },
    Theme {
        name: "catppuccin",
        text_dim: Color::Rgb(0x8b, 0x93, 0xad),
        text_muted: Color::Rgb(0xa5, 0xae, 0xc7),
        text_soft: Color::Rgb(0xa6, 0xad, 0xc8),
        text_base: Color::Rgb(0xcd, 0xd6, 0xf4),
        text_bright: Color::Rgb(0xf5, 0xe0, 0xdc),
        border: Color::Rgb(0x31, 0x32, 0x44),
        accent: Color::Rgb(0xcb, 0xa6, 0xf7),
        download_stops: [
            [0x89, 0xb4, 0xfa],
            [0x74, 0xc7, 0xec],
            [0x89, 0xdc, 0xeb],
            [0x94, 0xe2, 0xd5],
            [0xff, 0xff, 0xff],
        ],
        upload_stops: [
            [0xa6, 0xe3, 0xa1],
            [0x94, 0xe2, 0xd5],
            [0xf9, 0xe2, 0xaf],
            [0xfa, 0xb3, 0x87],
            [0xff, 0xff, 0xff],
        ],
        good: Color::Rgb(0xa6, 0xe3, 0xa1),
        warn: Color::Rgb(0xf9, 0xe2, 0xaf),
        bad: Color::Rgb(0xf3, 0x8b, 0xa8),
    },
    Theme {
        name: "tokyo-night",
        text_dim: Color::Rgb(0x7f, 0x8b, 0xb8),
        text_muted: Color::Rgb(0x8f, 0x9d, 0xcd),
        text_soft: Color::Rgb(0x9a, 0xa5, 0xce),
        text_base: Color::Rgb(0xa9, 0xb1, 0xd6),
        text_bright: Color::Rgb(0xc0, 0xca, 0xf5),
        border: Color::Rgb(0x1f, 0x23, 0x35),
        accent: Color::Rgb(0xbb, 0x9a, 0xf7),
        download_stops: [
            [0x3b, 0x82, 0xf6],
            [0x7a, 0xa2, 0xf7],
            [0x7d, 0xcf, 0xff],
            [0xbb, 0x9a, 0xf7],
            [0xff, 0xff, 0xff],
        ],
        upload_stops: [
            [0x9e, 0xce, 0x6a],
            [0xe0, 0xaf, 0x68],
            [0xff, 0x9e, 0x64],
            [0xf7, 0x76, 0x8e],
            [0xff, 0xff, 0xff],
        ],
        good: Color::Rgb(0x9e, 0xce, 0x6a),
        warn: Color::Rgb(0xe0, 0xaf, 0x68),
        bad: Color::Rgb(0xf7, 0x76, 0x8e),
    },
    Theme {
        name: "rose-pine",
        text_dim: Color::Rgb(0x6e, 0x6a, 0x86),
        text_muted: Color::Rgb(0x90, 0x8c, 0xaa),
        text_soft: Color::Rgb(0xe0, 0xde, 0xf4),
        text_base: Color::Rgb(0xe0, 0xde, 0xf4),
        text_bright: Color::Rgb(0xeb, 0x6f, 0x92),
        border: Color::Rgb(0x26, 0x23, 0x3a),
        accent: Color::Rgb(0xc4, 0xa7, 0xe7),
        download_stops: [
            [0x31, 0x74, 0x8f],
            [0x9c, 0xcf, 0xd8],
            [0xc4, 0xa7, 0xe7],
            [0xeb, 0xbc, 0xba],
            [0xff, 0xff, 0xff],
        ],
        upload_stops: [
            [0xeb, 0x6f, 0x92],
            [0xf6, 0xc1, 0x77],
            [0xeb, 0xbc, 0xba],
            [0x9c, 0xcf, 0xd8],
            [0xff, 0xff, 0xff],
        ],
        good: Color::Rgb(0x9c, 0xcf, 0xd8),
        warn: Color::Rgb(0xf6, 0xc1, 0x77),
        bad: Color::Rgb(0xeb, 0x6f, 0x92),
    },
    Theme {
        name: "kanagawa",
        text_dim: Color::Rgb(0x72, 0x71, 0x69),
        text_muted: Color::Rgb(0x93, 0x8a, 0xa9),
        text_soft: Color::Rgb(0xc8, 0xc0, 0x93),
        text_base: Color::Rgb(0xdc, 0xd7, 0xba),
        text_bright: Color::Rgb(0x7e, 0x9c, 0xd8),
        border: Color::Rgb(0x2a, 0x2a, 0x37),
        accent: Color::Rgb(0x95, 0x7f, 0xb8),
        download_stops: [
            [0x2d, 0x4f, 0x67],
            [0x7e, 0x9c, 0xd8],
            [0x7f, 0xb4, 0xca],
            [0x93, 0x8a, 0xa9],
            [0xff, 0xff, 0xff],
        ],
        upload_stops: [
            [0x76, 0x94, 0x6a],
            [0xc0, 0xa3, 0x6e],
            [0xe6, 0xc3, 0x84],
            [0xff, 0x5d, 0x62],
            [0xff, 0xff, 0xff],
        ],
        good: Color::Rgb(0x76, 0x94, 0x6a),
        warn: Color::Rgb(0xc0, 0xa3, 0x6e),
        bad: Color::Rgb(0xc3, 0x40, 0x43),
    },
    Theme {
        name: "ansi",
        text_dim: Color::DarkGray,
        text_muted: Color::Gray,
        text_soft: Color::Gray,
        text_base: Color::White,
        text_bright: Color::White,
        border: Color::DarkGray,
        accent: Color::Cyan,
        download_stops: [
            [0x3b, 0x82, 0xf6],
            [0x60, 0xa5, 0xfa],
            [0x93, 0xc5, 0xfd],
            [0xa5, 0xf3, 0xfc],
            [0xe0, 0xf2, 0xfe],
        ],
        upload_stops: [
            [0x10, 0xb9, 0x81],
            [0x34, 0xd3, 0x99],
            [0x6e, 0xe7, 0xb7],
            [0xfd, 0xe0, 0x47],
            [0xfe, 0xf9, 0xc3],
        ],
        good: Color::Green,
        warn: Color::Yellow,
        bad: Color::Red,
    },
];

pub const BUILTIN_THEMES: &[&str] = &[
    "default",
    "linear",
    "nord",
    "dracula",
    "gruvbox",
    "forest",
    "monochrome",
    "catppuccin",
    "tokyo-night",
    "rose-pine",
    "kanagawa",
    "ansi",
];

impl Theme {
    pub fn by_name(name: &str, no_color: bool) -> Self {
        if no_color {
            return Self::ansi();
        }
        THEMES
            .iter()
            .find(|t| t.name.eq_ignore_ascii_case(name))
            .copied()
            .unwrap_or(THEMES[0])
    }

    pub fn ansi() -> Self {
        THEMES
            .iter()
            .find(|t| t.name == "ansi")
            .copied()
            .unwrap_or(THEMES[0])
    }

    pub fn download_color(&self, t: f64) -> Color {
        five_stop_gradient(self.download_stops, t)
    }

    pub fn upload_color(&self, t: f64) -> Color {
        five_stop_gradient(self.upload_stops, t)
    }
}

pub fn five_stop_gradient(stops: [[u8; 3]; 5], t: f64) -> Color {
    let t = t.clamp(0.0, 1.0);
    let segment = t * 4.0;
    let mut idx = segment.floor() as usize;
    if idx >= 4 {
        idx = 3;
    }
    let local_t = segment - idx as f64;
    let r1 = stops[idx][0] as f64;
    let g1 = stops[idx][1] as f64;
    let b1 = stops[idx][2] as f64;
    let r2 = stops[idx + 1][0] as f64;
    let g2 = stops[idx + 1][1] as f64;
    let b2 = stops[idx + 1][2] as f64;
    Color::Rgb(
        (r1 + (r2 - r1) * local_t).round() as u8,
        (g1 + (g2 - g1) * local_t).round() as u8,
        (b1 + (b2 - b1) * local_t).round() as u8,
    )
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn builtin_themes() {
        for &name in BUILTIN_THEMES {
            let t = Theme::by_name(name, false);
            assert_eq!(t.name, name);
        }
    }
}
