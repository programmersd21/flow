package ui

import "github.com/charmbracelet/bubbles/key"

type KeyMap struct {
	Quit          key.Binding
	Esc           key.Binding
	Reset         key.Binding
	Interface     key.Binding
	InterfaceInfo key.Binding
	Unit          key.Binding
	Pause         key.Binding
	Help          key.Binding
	Mode          key.Binding
	Processes     key.Binding
	Bits          key.Binding
	Display       key.Binding
	Faster        key.Binding
	Slower        key.Binding
	Themes        key.Binding
	Repo          key.Binding
	Issues        key.Binding
	Discussions   key.Binding
	Donate        key.Binding
	Window        key.Binding
	Snapshot      key.Binding
	Scale         key.Binding
	Grid          key.Binding
	Chrome        key.Binding
	Settings      key.Binding
	OpenPorts     key.Binding
	ScrollUp      key.Binding
	ScrollDown    key.Binding
}

func DefaultKeyMap() KeyMap {
	return KeyMap{
		Quit: key.NewBinding(
			key.WithKeys("q", "ctrl+c"),
			key.WithHelp("q", "quit"),
		),
		Esc: key.NewBinding(
			key.WithKeys("esc"),
			key.WithHelp("esc", "back"),
		),
		Reset: key.NewBinding(
			key.WithKeys("r"),
			key.WithHelp("r", "reset peaks"),
		),
		Interface: key.NewBinding(
			key.WithKeys("i"),
			key.WithHelp("i", "cycle interface"),
		),
		InterfaceInfo: key.NewBinding(
			key.WithKeys("I"),
			key.WithHelp("I", "interface info"),
		),
		Unit: key.NewBinding(
			key.WithKeys("c"),
			key.WithHelp("c", "cycle units"),
		),
		Pause: key.NewBinding(
			key.WithKeys("p"),
			key.WithHelp("p", "pause/resume"),
		),
		Help: key.NewBinding(
			key.WithKeys("?"),
			key.WithHelp("?", "open help"),
		),
		Mode: key.NewBinding(
			key.WithKeys("m"),
			key.WithHelp("m", "cycle view mode"),
		),
		Processes: key.NewBinding(
			key.WithKeys("n"),
			key.WithHelp("n", "network processes"),
		),
		Bits: key.NewBinding(
			key.WithKeys("b"),
			key.WithHelp("b", "toggle bits/bytes"),
		),
		Display: key.NewBinding(
			key.WithKeys("d"),
			key.WithHelp("d", "cycle display filter"),
		),
		Faster: key.NewBinding(
			key.WithKeys("+", "=", "kp+", "shift++", "shift+="),
			key.WithHelp("+", "faster refresh"),
		),
		Slower: key.NewBinding(
			key.WithKeys("-", "_", "kp-", "shift+-", "shift+_"),
			key.WithHelp("-", "slower refresh"),
		),
		Themes: key.NewBinding(
			key.WithKeys("t"),
			key.WithHelp("t", "choose theme"),
		),
		Repo: key.NewBinding(
			key.WithKeys("g"),
			key.WithHelp("g", "open github repo"),
		),
		Issues: key.NewBinding(
			key.WithKeys("u"),
			key.WithHelp("u", "open issues"),
		),
		Discussions: key.NewBinding(
			key.WithKeys("x"),
			key.WithHelp("x", "open discussions"),
		),
		Donate: key.NewBinding(
			key.WithKeys("$", "v"),
			key.WithHelp("$", "sponsor / donate"),
		),
		Window: key.NewBinding(
			key.WithKeys("w"),
			key.WithHelp("w", "cycle time window"),
		),
		Snapshot: key.NewBinding(
			key.WithKeys("s"),
			key.WithHelp("s", "export snapshot"),
		),
		Scale: key.NewBinding(
			key.WithKeys("S"),
			key.WithHelp("S", "cycle graph scale"),
		),
		Grid: key.NewBinding(
			key.WithKeys("G"),
			key.WithHelp("G", "toggle gridlines"),
		),
		Chrome: key.NewBinding(
			key.WithKeys("h"),
			key.WithHelp("h", "toggle header/footer"),
		),
		Settings: key.NewBinding(
			key.WithKeys("o"),
			key.WithHelp("o", "settings menu"),
		),
		OpenPorts: key.NewBinding(
			key.WithKeys("l"),
			key.WithHelp("l", "open ports"),
		),
		ScrollUp: key.NewBinding(
			key.WithKeys("up", "k"),
			key.WithHelp("k", "scroll up"),
		),
		ScrollDown: key.NewBinding(
			key.WithKeys("down", "j"),
			key.WithHelp("j", "scroll down"),
		),
	}
}
