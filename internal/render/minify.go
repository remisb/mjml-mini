package render

import (
	"strings"
)

// inline elements keep a space between them: "<b>a</b> <i>b</i>" must not
// become "ab".
var inline = map[string]bool{
	"a": true, "abbr": true, "b": true, "bdi": true, "bdo": true, "cite": true, "code": true, "del": true,
	"dfn": true, "em": true, "font": true, "i": true, "img": true, "ins": true, "kbd": true, "label": true,
	"mark": true, "q": true, "s": true, "samp": true, "small": true, "span": true, "strike": true,
	"strong": true, "sub": true, "sup": true, "time": true, "u": true, "var": true,
}

// verbatim elements keep their contents as written.
var verbatim = []string{"pre", "textarea", "script", "style"}

// Minify removes the indentation MJML's templates leave: whitespace between
// two tags goes unless both are inline elements, other runs of whitespace in
// text become one space. Tags, comments (Outlook's conditional ones
// included) and the contents of pre, textarea, script and style are kept as
// they are.
func Minify(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	prevInline := false
	for i := 0; i < len(s); {
		if startsTag(s, i) {
			j, name := tagEnd(s, i)
			tag := s[i:j]
			i = j
			prevInline = inline[name]
			switch {
			case strings.HasPrefix(tag, "<!--"):
				b.WriteString(minifyComment(tag))
			case name != "" && !strings.HasPrefix(tag, "</") && isVerbatim(name):
				b.WriteString(minifyTag(tag))
				end := closeTag(s, i, name)
				if name == "style" {
					// CSS reads any run of whitespace as one space.
					b.WriteString(strings.Join(strings.Fields(s[i:end]), " "))
				} else {
					b.WriteString(s[i:end])
				}
				i = end
				prevInline = false
			default:
				b.WriteString(minifyTag(tag))
			}
			continue
		}
		j := i + 1
		for j < len(s) && !startsTag(s, j) {
			j++
		}
		nextInline := false
		if j < len(s) {
			_, name := tagEnd(s, j)
			nextInline = inline[name]
		}
		b.WriteString(collapse(s[i:j], prevInline, nextInline))
		i = j
	}
	return strings.TrimSpace(b.String())
}

// minifyComment minifies what a conditional comment shows Outlook and keeps
// other comments as they are.
func minifyComment(c string) string {
	if !strings.HasPrefix(c, "<!--[if ") {
		return c
	}
	open := strings.Index(c, "]>")
	end := strings.LastIndex(c, "<![endif]-->")
	if open < 0 || end < open+2 {
		return c
	}
	return c[:open+2] + Minify(c[open+2:end]) + c[end:]
}

// minifyTag collapses the whitespace between a tag's attributes, leaving
// quoted values alone.
func minifyTag(tag string) string {
	var b strings.Builder
	var quote byte
	space := false
	for k := 0; k < len(tag); k++ {
		c := tag[k]
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case isSpaceByte(c):
			space = true
			continue
		case c == '"' || c == '\'':
			quote = c
		}
		if space {
			if c != '>' && !(c == '/' && k+1 < len(tag) && tag[k+1] == '>') {
				b.WriteByte(' ')
			}
			space = false
		}
		b.WriteByte(c)
	}
	return b.String()
}

// startsTag reports whether a tag, comment or declaration starts at i; a
// '<' before anything else is text.
func startsTag(s string, i int) bool {
	if s[i] != '<' || i+1 >= len(s) {
		return false
	}
	c := s[i+1]
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '/' || c == '!' || c == '?'
}

func isVerbatim(name string) bool {
	for _, v := range verbatim {
		if v == name {
			return true
		}
	}
	return false
}

// tagEnd returns the end of the tag, comment or declaration at i and the
// lower-cased element name, "" for comments and declarations.
func tagEnd(s string, i int) (int, string) {
	if strings.HasPrefix(s[i:], "<!--") {
		if k := strings.Index(s[i+4:], "-->"); k >= 0 {
			return i + 4 + k + 3, ""
		}
		return len(s), ""
	}
	j := i + 1
	if j < len(s) && s[j] == '/' {
		j++
	}
	start := j
	for j < len(s) && (s[j] >= 'a' && s[j] <= 'z' || s[j] >= 'A' && s[j] <= 'Z' || s[j] >= '0' && s[j] <= '9' || s[j] == ':' || s[j] == '-') {
		j++
	}
	name := strings.ToLower(s[start:j])
	var quote byte
	for ; j < len(s); j++ {
		switch c := s[j]; {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'':
			quote = c
		case c == '>':
			return j + 1, name
		}
	}
	return len(s), name
}

func closeTag(s string, i int, name string) int {
	lower := strings.ToLower(s[i:])
	k := strings.Index(lower, "</"+name)
	if k < 0 {
		return len(s)
	}
	return i + k
}

func isSpaceByte(c byte) bool { return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f' }

// collapse shortens the whitespace in a text between two tags.
func collapse(text string, prevInline, nextInline bool) string {
	trimmed := strings.TrimFunc(text, func(r rune) bool { return r < 0x80 && isSpaceByte(byte(r)) })
	if trimmed == "" {
		if text != "" && prevInline && nextInline {
			return " "
		}
		return ""
	}
	var b strings.Builder
	if trimmed != text && isSpaceByte(text[0]) && prevInline {
		b.WriteByte(' ')
	}
	space := false
	for k := 0; k < len(trimmed); k++ {
		if isSpaceByte(trimmed[k]) {
			space = true
			continue
		}
		if space {
			b.WriteByte(' ')
			space = false
		}
		b.WriteByte(trimmed[k])
	}
	if isSpaceByte(text[len(text)-1]) && nextInline {
		b.WriteByte(' ')
	}
	return b.String()
}
