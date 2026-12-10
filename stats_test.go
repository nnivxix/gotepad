package main

import "testing"

func TestCountText(t *testing.T) {
	tests := []struct {
		text string
		want textStats
		str  string
	}{
		{"", textStats{0, 0}, "0 chars, 0 words"},
		{"a", textStats{1, 1}, "1 char, 1 word"},
		{"hello world", textStats{11, 2}, "11 chars, 2 words"},
		{"  hello \n\tworld  ", textStats{17, 2}, "17 chars, 2 words"},
		{"héllo 世界", textStats{8, 2}, "8 chars, 2 words"},
	}
	for _, tt := range tests {
		got := countText(tt.text)
		if got != tt.want {
			t.Errorf("countText(%q) = %+v, want %+v", tt.text, got, tt.want)
		}
		if got.String() != tt.str {
			t.Errorf("countText(%q).String() = %q, want %q", tt.text, got.String(), tt.str)
		}
	}
}
