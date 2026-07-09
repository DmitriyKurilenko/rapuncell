package tui

import "github.com/charmbracelet/bubbles/key"

type KeyMap struct {
	Up       key.Binding
	Down     key.Binding
	Q        key.Binding
	Space    key.Binding
	Enter    key.Binding
	R        key.Binding
	F        key.Binding
	X        key.Binding
	A        key.Binding
	Esc      key.Binding
	Tab      key.Binding
	ShiftTab key.Binding
	Question key.Binding
}

func DefaultKeyMap() KeyMap {
	return KeyMap{
		Up:       key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "up")),
		Down:     key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "down")),
		Q:        key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit")),
		Space:    key.NewBinding(key.WithKeys(" "), key.WithHelp("space", "select")),
		Enter:    key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "details")),
		R:        key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "rescan")),
		F:        key.NewBinding(key.WithKeys("f"), key.WithHelp("f", "fix selected")),
		X:        key.NewBinding(key.WithKeys("x"), key.WithHelp("x", "advanced repair")),
		A:        key.NewBinding(key.WithKeys("a"), key.WithHelp("a", "select all")),
		Esc:      key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "back")),
		Tab:      key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "next")),
		ShiftTab: key.NewBinding(key.WithKeys("shift+tab"), key.WithHelp("s-tab", "prev")),
		Question: key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "help")),
	}
}
