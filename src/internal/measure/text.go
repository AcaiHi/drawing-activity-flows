package measure

import (
	"strings"
	"unicode"
)

// IsWideRune reports whether r occupies approximately one full-width CJK em.
func IsWideRune(r rune) bool {
	if r >= 0x1100 && r <= 0x115F {
		return true
	}
	if r >= 0x2E80 && r <= 0xA4CF && r != 0x303F {
		return true
	}
	if r >= 0xAC00 && r <= 0xD7A3 {
		return true
	}
	if r >= 0xF900 && r <= 0xFAFF {
		return true
	}
	if r >= 0xFE10 && r <= 0xFE6F {
		return true
	}
	if r >= 0xFF00 && r <= 0xFF60 {
		return true
	}
	if r >= 0xFFE0 && r <= 0xFFE6 {
		return true
	}
	if r >= 0x20000 && r <= 0x3FFFD {
		return true
	}
	// Full-width / CJK punctuation like em-dash, quotation marks, slashes.
	switch r {
	case '—', '–', '…', '「', '」', '『', '』', '（', '）', '、', '，', '。', '：', '；', '？', '！', '／', '～':
		return true
	}
	return false
}

// TextWidth estimates the rendered pixel width of a single line of text.
// Uses conservative CJK-aware metrics (full-width ~1.05em, half-width ~0.58em)
// so text never overflows boxes or collides with adjacent elements.
func TextWidth(s string, fontSize float64, bold bool) float64 {
	if s == "" || fontSize <= 0 {
		return 0
	}
	var em float64
	for _, r := range s {
		switch {
		case IsWideRune(r):
			em += 1.05
		case r == ' ':
			em += 0.34
		case r == 'i' || r == 'l' || r == 'I' || r == '|' || r == '.' || r == ',' || r == ':' || r == ';' || r == '\'' || r == '!':
			em += 0.36
		case r == 'M' || r == 'W' || r == '@' || r == '%' || r == '&':
			em += 0.78
		case unicode.IsUpper(r):
			em += 0.68
		default:
			em += 0.58
		}
	}
	w := em * fontSize
	if bold {
		w *= 1.04
	}
	return w
}

// SplitLines normalizes CRLF/CR and splits on '\n'.
func SplitLines(s string) []string {
	if s == "" {
		return nil
	}
	norm := strings.ReplaceAll(s, "\r\n", "\n")
	norm = strings.ReplaceAll(norm, "\r", "\n")
	return strings.Split(norm, "\n")
}

// MaxLineWidth returns the maximum estimated width across all lines in s.
func MaxLineWidth(s string, fontSize float64, bold bool) float64 {
	var maxW float64
	for _, line := range SplitLines(s) {
		if w := TextWidth(line, fontSize, bold); w > maxW {
			maxW = w
		}
	}
	return maxW
}

// FullWidthEquiv estimates length in full-width CJK characters (for lint warnings).
func FullWidthEquiv(s string) float64 {
	var count float64
	for _, r := range s {
		if IsWideRune(r) {
			count += 1.0
		} else {
			count += 0.55
		}
	}
	return count
}
