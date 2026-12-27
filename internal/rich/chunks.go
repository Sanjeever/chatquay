package rich

import (
	"strings"
	"unicode/utf8"
)

// Chunks keeps paragraph breaks when possible and never splits a UTF-8 rune.
// Concatenating the parts recovers the original document.
func Chunks(text string) []string {
	if strings.TrimSpace(text) == "" {
		return nil
	}
	var parts []string
	for len(text) > 0 {
		end := min(2400, len(text))
		if end < len(text) {
			for !utf8.RuneStart(text[end]) {
				end--
			}
			if n := strings.LastIndexByte(text[:end], '\n'); n >= 1200 {
				end = n + 1
			}
		}
		parts = append(parts, text[:end])
		text = text[end:]
	}
	return parts
}
