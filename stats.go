package main

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// textStats holds the counts shown in the status bar.
type textStats struct {
	Chars int
	Words int
}

// countText counts characters (Unicode code points) and whitespace-separated words.
func countText(text string) textStats {
	return textStats{
		Chars: utf8.RuneCountInString(text),
		Words: len(strings.Fields(text)),
	}
}

func (s textStats) String() string {
	return fmt.Sprintf("%s, %s", plural(s.Chars, "char"), plural(s.Words, "word"))
}

func plural(n int, unit string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, unit)
	}
	return fmt.Sprintf("%d %ss", n, unit)
}
