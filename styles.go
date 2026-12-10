package main

import (
	"github.com/golang-gui/goui/style"
	"github.com/golang-gui/goui/theme/modern"
	"github.com/golang-gui/goui/ui"
)

// styleSheet returns the Modern sheet with app-specific overrides.
func styleSheet(settings modern.Settings) style.StyleSheet {
	rules := modern.Rules(modern.Options{
		Dark:        settings.ColorScheme() == ui.ColorSchemeDark,
		AccentColor: settings.AccentColor(),
		FontFamily:  settings.FontFamily(),
		FontSize:    settings.FontSize(),
	})

	// Remove the focus outline on the editor: the focused frame reuses the
	// normal frame's border instead of Modern's 2px accent border.
	frame := style.Sheet(rules...).Resolve(style.Sel{Name: "text-view", Part: "frame"})
	focused := style.Name("text-view").Part("frame").State(style.Focused)
	if c, ok := frame.BorderColor(); ok {
		focused = focused.BorderColor(c)
	}
	if w, ok := frame.BorderWidth(); ok {
		focused = focused.BorderWidth(w)
	}

	return style.Sheet(append(rules, focused)...)
}
