// Package plain turns the HTML inside MJML's text components into plain
// text for an email's text/plain alternative.
//
// It reads the HTML a template writes in mj-text, mj-button and mj-table:
// paragraphs, headings, lists and table rows become lines, links become
// "text (url)", entities are decoded, and style, script and images are left
// out. It is a reading aid, not an HTML renderer.
package plain

import (
	"html"
	"strings"
	"unicode"
)

// blocks end a line; paragraph-like ones leave a blank line too.
var blocks = map[string]int{
	"address": 1, "article": 2, "blockquote": 2, "br": 1, "dd": 1, "div": 1, "dl": 2, "dt": 1,
	"footer": 1, "h1": 2, "h2": 2, "h3": 2, "h4": 2, "h5": 2, "h6": 2, "header": 1, "hr": 2,
	"li": 1, "ol": 2, "p": 2, "pre": 2, "section": 2, "table": 2, "tr": 1, "ul": 2,
}

// skipped elements have no readable text.
var skipped = map[string]bool{"head": true, "script": true, "style": true, "title": true}

type writer struct {
	b       strings.Builder
	space   bool // a space is due before the next word
	newline int  // newlines due before the next word
	cells   int  // cells written in the current row
	pre     int  // depth inside <pre>
	links   []link
}

type link struct {
	href  string
	start int // offset of the link's text in b
}

func (w *writer) text(s string) {
	if w.pre > 0 {
		w.flush()
		w.b.WriteString(s)
		return
	}
	words := strings.Fields(s)
	if len(words) == 0 {
		if s != "" {
			w.space = true
		}
		return
	}
	if strings.TrimLeftFunc(s, unicode.IsSpace) != s {
		w.space = true
	}
	for i, word := range words {
		if i > 0 {
			w.space = true
		}
		w.flush()
		w.b.WriteString(word)
	}
	if strings.TrimRightFunc(s, unicode.IsSpace) != s {
		w.space = true
	}
}

// flush writes the separators due before the next word.
func (w *writer) flush() {
	if w.b.Len() == 0 {
		w.newline, w.space = 0, false
		return
	}
	switch {
	case w.newline > 0:
		w.b.WriteString(strings.Repeat("\n", w.newline))
	case w.space:
		w.b.WriteByte(' ')
	}
	w.newline, w.space = 0, false
}

func (w *writer) block(n int) {
	w.newline = max(w.newline, n)
	w.space = false
}

// Text returns fragment's readable text.
func Text(fragment string) string {
	w := &writer{}
	skip := ""
	for i := 0; i < len(fragment); {
		if fragment[i] != '<' || i+1 >= len(fragment) || !isTagStart(fragment[i+1]) {
			j := i + 1
			for j < len(fragment) && !(fragment[j] == '<' && j+1 < len(fragment) && isTagStart(fragment[j+1])) {
				j++
			}
			if skip == "" {
				w.text(html.UnescapeString(fragment[i:j]))
			}
			i = j
			continue
		}
		end, name, closing, attrs := tag(fragment, i)
		i = end
		if skip != "" {
			if closing && name == skip {
				skip = ""
			}
			continue
		}
		if skipped[name] && !closing {
			skip = name
			continue
		}
		w.element(name, closing, attrs)
	}
	return tidy(w.b.String())
}

func isTagStart(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '/' || c == '!'
}

func (w *writer) element(name string, closing bool, attrs string) {
	if n, ok := blocks[name]; ok {
		w.block(n)
	}
	switch name {
	case "pre":
		if closing {
			w.pre = max(0, w.pre-1)
		} else {
			w.pre++
		}
	case "tr":
		w.cells = 0
	case "td", "th":
		if !closing {
			if w.cells > 0 {
				w.space = false
				w.flush()
				w.b.WriteString(" |")
				w.space = true
			}
			w.cells++
		}
	case "li":
		if !closing {
			w.flush()
			w.b.WriteString("- ")
		}
	case "a":
		if !closing {
			w.flush()
			w.links = append(w.links, link{href: html.UnescapeString(attr(attrs, "href")), start: w.b.Len()})
			return
		}
		if len(w.links) == 0 {
			return
		}
		l := w.links[len(w.links)-1]
		w.links = w.links[:len(w.links)-1]
		label := strings.TrimSpace(w.b.String()[min(l.start, w.b.Len()):])
		if suffix := linkSuffix(l.href, label); suffix != "" {
			w.flush()
			if label != "" {
				w.b.WriteByte(' ')
			}
			w.b.WriteString(suffix)
		}
	}
}

// linkSuffix is what follows a link's text: its address in parentheses,
// unless the text already says it or the link goes nowhere.
func linkSuffix(href, label string) string {
	h := strings.TrimSpace(href)
	lower := strings.ToLower(h)
	switch {
	case h == "", strings.HasPrefix(h, "#"), strings.HasPrefix(lower, "javascript:"):
		return ""
	case h == label, strings.TrimPrefix(h, "mailto:") == label, strings.TrimPrefix(h, "tel:") == label:
		return ""
	case label == "":
		return h
	}
	return "(" + h + ")"
}

// Link is a button's text: its label and where it goes.
func Link(label, href string) string {
	label = Text(label)
	if suffix := linkSuffix(html.UnescapeString(href), label); suffix != "" {
		if label == "" {
			return suffix
		}
		return label + " " + suffix
	}
	return label
}

// tag reads the tag at i: its end, lower-cased name, whether it closes and
// its attributes as written.
func tag(s string, i int) (end int, name string, closing bool, attrs string) {
	if strings.HasPrefix(s[i:], "<!--") {
		if k := strings.Index(s[i+4:], "-->"); k >= 0 {
			return i + 4 + k + 3, "", false, ""
		}
		return len(s), "", false, ""
	}
	j := i + 1
	if j < len(s) && s[j] == '/' {
		closing = true
		j++
	}
	start := j
	for j < len(s) && (s[j] >= 'a' && s[j] <= 'z' || s[j] >= 'A' && s[j] <= 'Z' || s[j] >= '0' && s[j] <= '9' || s[j] == '-' || s[j] == ':') {
		j++
	}
	name = strings.ToLower(s[start:j])
	attrStart := j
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
			return j + 1, name, closing, s[attrStart:j]
		}
	}
	return len(s), name, closing, s[attrStart:]
}

// attr finds an attribute's value in a tag's attribute text.
func attr(attrs, name string) string {
	for i := 0; i < len(attrs); {
		for i < len(attrs) && (attrs[i] == ' ' || attrs[i] == '\t' || attrs[i] == '\n' || attrs[i] == '\r' || attrs[i] == '/') {
			i++
		}
		start := i
		for i < len(attrs) && attrs[i] != '=' && attrs[i] != ' ' && attrs[i] != '\t' && attrs[i] != '\n' && attrs[i] != '\r' && attrs[i] != '/' {
			i++
		}
		key := strings.ToLower(attrs[start:i])
		if i >= len(attrs) || attrs[i] != '=' {
			if key == "" {
				i++
			}
			continue
		}
		i++
		value := ""
		if i < len(attrs) && (attrs[i] == '"' || attrs[i] == '\'') {
			q := attrs[i]
			end := strings.IndexByte(attrs[i+1:], q)
			if end < 0 {
				end = len(attrs) - i - 1
			}
			value = attrs[i+1 : i+1+end]
			i += end + 2
		} else {
			vs := i
			for i < len(attrs) && attrs[i] != ' ' && attrs[i] != '\t' && attrs[i] != '\n' {
				i++
			}
			value = attrs[vs:i]
		}
		if key == name {
			return value
		}
	}
	return ""
}

// tidy trims the ends of lines (their starts only matter in pre, the one
// place they can have spaces) and keeps at most one blank line in a row.
func tidy(s string) string {
	lines := strings.Split(s, "\n")
	out := lines[:0]
	blank := 0
	for _, l := range lines {
		l = strings.TrimRight(l, " \t")
		if l == "" {
			blank++
			if blank > 1 {
				continue
			}
		} else {
			blank = 0
		}
		out = append(out, l)
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}
