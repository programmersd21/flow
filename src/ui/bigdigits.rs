const DIGIT_SIZE: usize = 5;

const DIGIT_PATTERNS: &[(char, [u8; 25])] = &[
    (
        '0',
        [
            1, 1, 1, 1, 1, 1, 1, 0, 1, 1, 1, 1, 0, 1, 1, 1, 1, 0, 1, 1, 1, 1, 1, 1, 1,
        ],
    ),
    (
        '1',
        [
            0, 0, 0, 1, 1, 0, 0, 0, 1, 1, 0, 0, 0, 1, 1, 0, 0, 0, 1, 1, 0, 0, 0, 1, 1,
        ],
    ),
    (
        '2',
        [
            1, 1, 1, 1, 1, 0, 0, 0, 1, 1, 1, 1, 1, 1, 1, 1, 1, 0, 0, 0, 1, 1, 1, 1, 1,
        ],
    ),
    (
        '3',
        [
            1, 1, 1, 1, 1, 0, 0, 0, 1, 1, 1, 1, 1, 1, 1, 0, 0, 0, 1, 1, 1, 1, 1, 1, 1,
        ],
    ),
    (
        '4',
        [
            1, 1, 0, 1, 1, 1, 1, 0, 1, 1, 1, 1, 1, 1, 1, 0, 0, 0, 1, 1, 0, 0, 0, 1, 1,
        ],
    ),
    (
        '5',
        [
            1, 1, 1, 1, 1, 1, 1, 0, 0, 0, 1, 1, 1, 1, 1, 0, 0, 0, 1, 1, 1, 1, 1, 1, 1,
        ],
    ),
    (
        '6',
        [
            1, 1, 1, 1, 1, 1, 1, 0, 0, 0, 1, 1, 1, 1, 1, 1, 1, 0, 1, 1, 1, 1, 1, 1, 1,
        ],
    ),
    (
        '7',
        [
            1, 1, 1, 1, 1, 0, 0, 0, 1, 1, 0, 0, 0, 1, 1, 0, 0, 0, 1, 1, 0, 0, 0, 1, 1,
        ],
    ),
    (
        '8',
        [
            1, 1, 1, 1, 1, 1, 1, 0, 1, 1, 1, 1, 1, 1, 1, 1, 1, 0, 1, 1, 1, 1, 1, 1, 1,
        ],
    ),
    (
        '9',
        [
            1, 1, 1, 1, 1, 1, 1, 0, 1, 1, 1, 1, 1, 1, 1, 0, 0, 0, 1, 1, 1, 1, 1, 1, 1,
        ],
    ),
];

pub fn split_hero_number(mut val: f64, bits: bool) -> (String, &'static str) {
    if !val.is_finite() || val < 0.0 {
        val = 0.0;
    }
    if bits {
        val *= 8.0;
    }

    let units: &[&str] = if bits {
        &["b/s", "Kb/s", "Mb/s", "Gb/s", "Tb/s", "Pb/s"]
    } else {
        &["B/s", "KB/s", "MB/s", "GB/s", "TB/s", "PB/s"]
    };

    let mut ui = 0;
    while val >= 1000.0 && ui < units.len() - 1 {
        val /= 1000.0;
        ui += 1;
    }
    if val > 9999.0 {
        val = 9999.0;
    }

    let num = if val >= 100.0 {
        format!("{:.0}", val)
    } else if val >= 10.0 {
        format!("{:.1}", val)
    } else if val > 0.05 {
        format!("{:.2}", val)
    } else {
        "0".to_string()
    };

    let num = if num != "0" && num.contains('.') {
        num.trim_end_matches('0').trim_end_matches('.').to_string()
    } else {
        num
    };

    let num = if num.len() > 4 {
        format!("{:.0}", val)
    } else {
        num
    };

    (num, units[ui])
}

pub fn render_big_digits(num: &str) -> [String; DIGIT_SIZE] {
    let mut rows: [String; DIGIT_SIZE] = Default::default();

    for (i, ch) in num.chars().enumerate() {
        if i > 0 {
            for row in rows.iter_mut().take(DIGIT_SIZE) {
                row.push(' ');
            }
        }
        if ch == '.' {
            for row in rows.iter_mut().take(DIGIT_SIZE - 1) {
                row.push_str("  ");
            }
            rows[DIGIT_SIZE - 1].push_str("██");
            continue;
        }

        let pattern = DIGIT_PATTERNS
            .iter()
            .find(|(c, _)| *c == ch)
            .map(|(_, p)| p)
            .unwrap_or(&[0; 25]);

        for r in 0..DIGIT_SIZE {
            for c in 0..DIGIT_SIZE {
                if pattern[r * DIGIT_SIZE + c] == 1 {
                    rows[r].push('█');
                } else {
                    rows[r].push(' ');
                }
            }
        }
    }
    rows
}
