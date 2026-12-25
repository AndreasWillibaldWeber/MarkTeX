// SPDX-FileCopyrightText: 2026 Andreas W. Weber
// SPDX-License-Identifier: GPL-3.0-or-later

// Package generator contains the LaTeX code generator that walks an AST and
// produces LaTeX output.
package generator

import "strings"

// escapeText escapes the ten LaTeX special characters in regular text content.
// This must NOT be applied to verbatim environments or URL arguments.
func escapeText(s string) string {
	// Process in a single pass to avoid double-escaping.
	var b strings.Builder
	b.Grow(len(s) + len(s)/4)
	for _, r := range s {
		switch r {
		case '\\':
			b.WriteString(`\textbackslash{}`)
		case '{':
			b.WriteString(`\{`)
		case '}':
			b.WriteString(`\}`)
		case '$':
			b.WriteString(`\$`)
		case '&':
			b.WriteString(`\&`)
		case '#':
			b.WriteString(`\#`)
		case '%':
			b.WriteString(`\%`)
		case '_':
			b.WriteString(`\_`)
		case '^':
			b.WriteString(`\textasciicircum{}`)
		case '~':
			b.WriteString(`\textasciitilde{}`)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// renderText escapes regular text content for LaTeX and translates ASCII
// arrows in prose: "Test -> Test" becomes "Test \to Test". Verbatim contexts
// (code spans, math, URLs, label keys) keep using escapeText directly.
func renderText(s string) string {
	s = escapeText(s)
	if !strings.Contains(s, "->") {
		return s
	}
	var b strings.Builder
	b.Grow(len(s) + 8)
	for i := 0; i < len(s); i++ {
		if s[i] == '-' && i+1 < len(s) && s[i+1] == '>' {
			b.WriteString(`\to`)
			// A TeX control word continues through ASCII letters, so \to
			// directly before a letter would swallow it ("a->b" must not
			// become "\tob"); {} ends the control word.
			if i+2 < len(s) && isASCIILetter(s[i+2]) {
				b.WriteString("{}")
			}
			i++ // skip '>'
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

func isASCIILetter(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

// escapeURL escapes characters in a URL for use inside \href{...}.
// hyperref handles most URL characters correctly; we only need to escape
// the small set of characters that break hyperref's argument parsing.
func escapeURL(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch r {
		case '%':
			b.WriteString(`\%`)
		case '#':
			b.WriteString(`\#`)
		case '{':
			b.WriteString(`\{`)
		case '}':
			b.WriteString(`\}`)
		case '\\':
			b.WriteString(`\textbackslash{}`)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}
