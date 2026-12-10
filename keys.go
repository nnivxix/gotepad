package main

import (
	"github.com/golang-gui/goui/gui"
	"github.com/golang-gui/goui/platform/events"
)

// installCommandArrowKeys makes Cmd+Left/Right jump to the start/end of the
// current line and Cmd+Up/Down jump to the start/end of the document, as on
// macOS. Shift extends the selection instead of moving it.
//
// The TextView consumes arrow keys itself in its target phase, so the handler
// is registered in the capture phase to run before it.
func installCommandArrowKeys(tv *gui.TextView) {
	c := gui.NewKeyEventController()
	c.SetPhase(gui.PhaseCapture)
	c.ConnectKeyDown(func(ctx gui.EventContext, event events.KeyEvent) {
		// Only Command (no Ctrl/Alt/Option), optionally with Shift.
		if event.Modifiers&^events.ModifierShift != events.ModifierCommand {
			return
		}
		sel := tv.Selection()
		target, ok := commandArrowTarget(tv.Model(), sel.Caret, event.Key)
		if !ok {
			return
		}
		anchor := target
		if event.Modifiers&events.ModifierShift != 0 {
			anchor = sel.Anchor
		}
		tv.SetSelection(gui.TextSelection{Anchor: anchor, Caret: target})
		event.PreventDefault()
		ctx.StopPropagation()
	})
	tv.AddEventController(c)
}

// commandArrowTarget returns the caret offset a Command+arrow key moves to.
// It reports false for keys that Command+arrow does not remap.
func commandArrowTarget(m *gui.TextModel, caret int, key events.Key) (int, bool) {
	switch key {
	case events.KeyArrowLeft, events.KeyArrowRight:
		r, err := m.LineRange(m.LineAt(caret))
		if err != nil {
			return 0, false
		}
		if key == events.KeyArrowLeft {
			return r.Start, true
		}
		return r.End, true
	case events.KeyArrowUp:
		return 0, true
	case events.KeyArrowDown:
		return m.Len(), true
	}
	return 0, false
}
