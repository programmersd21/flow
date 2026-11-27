use crate::app::View;

#[derive(Clone, Copy)]
pub struct Hint {
    pub keys: &'static str,
    pub desc: &'static str,
}

const fn hint(keys: &'static str, desc: &'static str) -> Hint {
    Hint { keys, desc }
}

const OVERVIEW: &[Hint] = &[
    hint("1-5", "views"),
    hint("/", "command"),
    hint("space", "pause"),
    hint("w", "window"),
    hint("t", "theme"),
    hint("?", "help"),
    hint("q", "quit"),
];

const PROCESSES: &[Hint] = &[
    hint("j/k", "move"),
    hint("s", "sort"),
    hint("/", "filter"),
    hint("esc", "clear"),
    hint("space", "pause"),
    hint("?", "help"),
    hint("q", "quit"),
];

const PROCESSES_FILTER: &[Hint] = &[
    hint("type", "filter"),
    hint("enter", "apply"),
    hint("esc", "cancel"),
    hint("⌫", "delete"),
];

const DIAGNOSTICS: &[Hint] = &[
    hint("j/k", "move"),
    hint("1-5", "views"),
    hint("t", "theme"),
    hint("S", "save"),
    hint("?", "help"),
    hint("q", "quit"),
];

const HISTORY: &[Hint] = &[
    hint("j/k", "scroll"),
    hint("e", "export"),
    hint("S", "save"),
    hint("1-5", "views"),
    hint("?", "help"),
    hint("q", "quit"),
];

const SETTINGS: &[Hint] = &[
    hint("j/k", "move"),
    hint("enter", "activate"),
    hint("←/→", "adjust"),
    hint("S", "save"),
    hint("?", "help"),
    hint("q", "quit"),
];

pub fn view_hints(view: View, filtering: bool) -> &'static [Hint] {
    match view {
        View::Overview => OVERVIEW,
        View::Processes => {
            if filtering {
                PROCESSES_FILTER
            } else {
                PROCESSES
            }
        }
        View::Diagnostics => DIAGNOSTICS,
        View::History => HISTORY,
        View::Settings => SETTINGS,
    }
}

pub fn help_sections() -> &'static [(&'static str, &'static [Hint])] {
    const NAVIGATION: &[Hint] = &[
        hint("1-5", "switch views"),
        hint("tab", "cycle views"),
        hint("j k / ↑ ↓", "move selection"),
        hint("g G", "first / last"),
        hint("/", "command palette"),
        hint("esc", "close overlay / clear filter"),
        hint("q", "quit"),
    ];
    const CONTROLS: &[Hint] = &[
        hint("space", "pause / resume"),
        hint("i", "cycle interface"),
        hint("b", "bits / bytes"),
        hint("u", "SI / IEC units"),
        hint("w", "time window"),
        hint("s", "scale / sort"),
        hint("g", "gridlines"),
        hint("a", "animations"),
        hint("t", "theme picker"),
    ];
    const DATA: &[Hint] = &[
        hint("j k", "move through rows"),
        hint("ctrl-d / ctrl-u", "page down / up"),
        hint("s", "sort processes"),
        hint("/", "filter processes"),
        hint("e", "export history"),
        hint("S", "save configuration"),
        hint("enter", "activate setting"),
        hint("← →", "adjust setting"),
    ];
    &[
        ("navigation", NAVIGATION),
        ("controls", CONTROLS),
        ("lists & data", DATA),
    ]
}
