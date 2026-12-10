package main

import (
	"github.com/golang-gui/goui/gui"
	"github.com/golang-gui/goui/gui/textedit"
	"github.com/golang-gui/goui/platform/events"
)

// installCommandArrowKeys adds macOS Command shortcuts to the editor:
//   - Cmd+Left/Right jump to the start/end of the current line.
//   - Cmd+Up/Down jump to the start/end of the document.
//   - Cmd+Backspace deletes the whole current line.
//
// Shift extends the selection instead of moving it for the arrow keys.
//
// The TextView consumes these keys itself in its target phase, so the handler
// is registered in the capture phase to run before it.
func installCommandArrowKeys(tv *gui.TextView) {
	c := gui.NewKeyEventController()
	c.SetPhase(gui.PhaseCapture)
	c.ConnectKeyDown(func(ctx gui.EventContext, event events.KeyEvent) {
		// Only Command (no Ctrl/Alt/Option), optionally with Shift.
		if event.Modifiers&^events.ModifierShift != events.ModifierCommand {
			return
		}
		if event.Key == events.KeyBackspace {
			deleteCurrentLine(tv)
			event.PreventDefault()
			ctx.StopPropagation()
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

// deleteCurrentLine removes the line containing the caret, together with one
// adjacent line break, and leaves the caret where the line was. The edit goes
// through the model, so it can be undone.
func deleteCurrentLine(tv *gui.TextView) {
	m := tv.Model()
	start, end := lineDeleteBounds(m, tv.Selection().Caret)
	if start == end {
		return
	}
	if err := m.Replace(textedit.Range{Start: start, End: end}, ""); err != nil {
		return
	}
	caret := min(start, m.Len())
	tv.SetSelection(gui.TextSelection{Anchor: caret, Caret: caret})
}

// lineDeleteBounds returns the byte range that removes the line containing
// caret. It takes the following line break, or the preceding one for the last
// line, so no empty row is left behind.
func lineDeleteBounds(m *gui.TextModel, caret int) (start, end int) {
	line := m.LineAt(caret)
	r, err := m.LineRange(line)
	if err != nil {
		return 0, 0
	}
	if line+1 < m.LineCount() {
		return r.Start, r.End + 1 // line breaks are a single LF after normalization
	}
	if line > 0 {
		prev, err := m.LineRange(line - 1)
		if err != nil {
			return 0, 0
		}
		return prev.End, r.End
	}
	return 0, m.Len()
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
