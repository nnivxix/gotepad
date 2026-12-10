package main

import (
	"testing"

	"github.com/golang-gui/goui/platform/events"
	"github.com/golang-gui/goui/ui"
)

func TestCommandArrowTarget(t *testing.T) {
	// Lines: "ab" [0,2), "cdef" [3,7), "g" [8,9)
	const text = "ab\ncdef\ng"
	m := ui.NewTextModel(text)

	tests := []struct {
		name  string
		caret int
		key   events.Key
		want  int
	}{
		{"left from middle of line 2 goes to its start", 5, events.KeyArrowLeft, 3},
		{"right from middle of line 2 goes to its end", 5, events.KeyArrowRight, 7},
		{"left on first line goes to 0", 1, events.KeyArrowLeft, 0},
		{"right on last line goes to document end", 8, events.KeyArrowRight, 9},
		{"up goes to document start", 6, events.KeyArrowUp, 0},
		{"down goes to document end", 1, events.KeyArrowDown, len(text)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := commandArrowTarget(m, tt.caret, tt.key)
			if !ok || got != tt.want {
				t.Fatalf("commandArrowTarget(caret=%d, key=%v) = %d, %v; want %d, true", tt.caret, tt.key, got, ok, tt.want)
			}
		})
	}

	if _, ok := commandArrowTarget(m, 0, events.KeyA); ok {
		t.Fatal("non-arrow key should not be remapped")
	}
}
