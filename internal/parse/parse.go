// Package parse reads MJML's XML-like syntax into a tree of nodes.
//
// It follows MJML's own parser (htmlparser2 with entities left undecoded):
// tag names are lower-cased, attribute names keep their case, attribute
// values are kept as written, and the contents of the elements in [RawTags]
// are raw HTML up to their closing tag. Unlike MJML it refuses what it cannot
// place instead of guessing: text outside those elements, a tag that is never
// closed or closed by another, an attribute written twice.
package parse

import (
	"bytes"
	"fmt"
	"strings"
	"unicode/utf8"
)

// RawTags are the elements whose content is raw HTML, kept as written.
var RawTags = map[string]bool{
	"mj-breakpoint":     true,
	"mj-button":         true,
	"mj-preview":        true,
	"mj-raw":            true,
	"mj-social-element": true,
	"mj-style":          true,
	"mj-table":          true,
	"mj-text":           true,
	"mj-title":          true,
}

// Error is a problem at a place in the source. Line and Col are 1-based;
// Col counts characters, not bytes.
type Error struct {
	Line, Col int
	Msg       string
}

func (e *Error) Error() string { return fmt.Sprintf("line %d, col %d: %s", e.Line, e.Col, e.Msg) }

// Attr is one attribute as written.
type Attr struct {
	Name, Value string
	Line, Col   int
}

// Node is an element, or a comment when Comment is set.
type Node struct {
	Tag      string
	Attrs    []Attr
	Children []*Node
	// Content is a raw element's HTML, trimmed, or a comment's whole text
	// ("<!-- ... -->").
	Content string
	Comment bool
	// Text marks text outside a raw element, which MJML ignores; it is kept
	// so validation can refuse it where it appears.
	Text      bool
	Line, Col int
}

// Attr returns the value of the attribute name and whether it is written.
func (n *Node) Attr(name string) (string, bool) {
	for _, a := range n.Attrs {
		if a.Name == name {
			return a.Value, true
		}
	}
	return "", false
}

type parser struct {
	src   []byte
	pos   int
	lines []int // byte offset of each line's start
}

// Parse reads an MJML document. The root element must be <mjml>; anything
// but whitespace, comments and declarations around it is an error.
func Parse(src []byte) (*Node, error) {
	p := &parser{src: src, lines: []int{0}}
	for i, b := range src {
		if b == '\n' {
			p.lines = append(p.lines, i+1)
		}
	}
	if bytes.HasPrefix(src, []byte("\xef\xbb\xbf")) {
		p.pos = 3
	}
	var root *Node
	var stack []*Node
	for p.pos < len(src) {
		start := p.pos
		switch {
		case p.has("<!--"):
			end := bytes.Index(src[p.pos+4:], []byte("-->"))
			if end < 0 {
				return nil, p.errAt(start, "comment is not closed")
			}
			text := string(src[p.pos+4 : p.pos+4+end])
			p.pos += 4 + end + 3
			if len(stack) > 0 {
				parent := stack[len(stack)-1]
				line, col := p.where(start)
				parent.Children = append(parent.Children, &Node{
					Tag: "mj-raw", Comment: true, Content: "<!-- " + strings.TrimSpace(text) + " -->",
					Line: line, Col: col,
				})
			}
		case p.has("<![CDATA["):
			end := bytes.Index(src[p.pos:], []byte("]]>"))
			if end < 0 {
				return nil, p.errAt(start, "CDATA section is not closed")
			}
			text := src[p.pos+9 : p.pos+end]
			if len(bytes.TrimSpace(text)) > 0 {
				if err := p.text(start, stack); err != nil {
					return nil, err
				}
			}
			p.pos += end + 3
		case p.has("<!") || p.has("<?"):
			// A doctype or an XML declaration.
			end := bytes.IndexByte(src[p.pos:], '>')
			if end < 0 {
				return nil, p.errAt(start, "declaration is not closed")
			}
			p.pos += end + 1
		case p.has("</"):
			p.pos += 2
			name := strings.ToLower(p.name())
			p.skipSpace()
			if !p.has(">") {
				return nil, p.errAt(start, fmt.Sprintf("closing tag </%s> is not closed with '>'", name))
			}
			p.pos++
			if len(stack) == 0 {
				return nil, p.errAt(start, fmt.Sprintf("closing tag </%s> has no opening tag", name))
			}
			top := stack[len(stack)-1]
			if top.Tag != name {
				return nil, p.errAt(start, fmt.Sprintf("closing tag </%s> does not match <%s> opened at line %d, col %d", name, top.Tag, top.Line, top.Col))
			}
			stack = stack[:len(stack)-1]
		case p.has("<") && p.pos+1 < len(src) && isNameStart(src[p.pos+1]):
			n, selfClosing, err := p.openTag()
			if err != nil {
				return nil, err
			}
			switch {
			case len(stack) > 0:
				parent := stack[len(stack)-1]
				parent.Children = append(parent.Children, n)
			case root != nil:
				return nil, p.errAt(start, fmt.Sprintf("<%s> follows the root element; a document has one <mjml>", n.Tag))
			default:
				root = n
			}
			if selfClosing {
				continue
			}
			if RawTags[n.Tag] {
				if err := p.rawContent(n); err != nil {
					return nil, err
				}
				continue
			}
			stack = append(stack, n)
		default:
			// Text up to the next tag.
			end := bytes.IndexByte(src[p.pos+1:], '<')
			if end < 0 {
				end = len(src)
			} else {
				end += p.pos + 1
			}
			text := src[p.pos:end]
			if trimmed := bytes.TrimLeft(text, " \t\r\n\f"); len(trimmed) > 0 {
				if err := p.text(end-len(trimmed), stack); err != nil {
					return nil, err
				}
			}
			p.pos = end
		}
	}
	if len(stack) > 0 {
		top := stack[len(stack)-1]
		return nil, &Error{top.Line, top.Col, fmt.Sprintf("<%s> is never closed", top.Tag)}
	}
	if root == nil {
		return nil, &Error{1, 1, "no <mjml> element"}
	}
	if root.Tag != "mjml" {
		return nil, &Error{root.Line, root.Col, fmt.Sprintf("the root element is <%s>; it must be <mjml>", root.Tag)}
	}
	return root, nil
}

// text records text at off in the open element, or refuses it outside one.
func (p *parser) text(off int, stack []*Node) error {
	if len(stack) == 0 {
		return p.errAt(off, "text outside the <mjml> element")
	}
	line, col := p.where(off)
	parent := stack[len(stack)-1]
	parent.Children = append(parent.Children, &Node{Text: true, Line: line, Col: col})
	return nil
}

func (p *parser) has(s string) bool { return bytes.HasPrefix(p.src[p.pos:], []byte(s)) }

func isNameStart(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b == '_' || b == ':'
}

func isSpace(b byte) bool { return b == ' ' || b == '\t' || b == '\n' || b == '\r' || b == '\f' }

func (p *parser) skipSpace() {
	for p.pos < len(p.src) && isSpace(p.src[p.pos]) {
		p.pos++
	}
}

// name reads a tag or attribute name: everything up to whitespace, '=', '>'
// or "/>".
func (p *parser) name() string {
	start := p.pos
	for p.pos < len(p.src) {
		b := p.src[p.pos]
		if isSpace(b) || b == '=' || b == '>' || b == '/' && p.pos+1 < len(p.src) && p.src[p.pos+1] == '>' || b == '<' {
			break
		}
		p.pos++
	}
	return string(p.src[start:p.pos])
}

func (p *parser) openTag() (*Node, bool, error) {
	start := p.pos
	p.pos++
	line, col := p.where(start)
	n := &Node{Tag: strings.ToLower(p.name()), Line: line, Col: col}
	for {
		p.skipSpace()
		if p.pos >= len(p.src) {
			return nil, false, p.errAt(start, fmt.Sprintf("<%s> is not closed with '>'", n.Tag))
		}
		switch {
		case p.has("/>"):
			p.pos += 2
			return n, true, nil
		case p.has(">"):
			p.pos++
			return n, false, nil
		case p.has("<"):
			return nil, false, p.errAt(start, fmt.Sprintf("<%s> is not closed with '>'", n.Tag))
		}
		aStart := p.pos
		aLine, aCol := p.where(aStart)
		name := p.name()
		if name == "" {
			// A stray character such as '/' or '=': skip it, as browsers do.
			p.pos++
			continue
		}
		value := ""
		p.skipSpace()
		if p.has("=") {
			p.pos++
			p.skipSpace()
			if p.pos < len(p.src) && (p.src[p.pos] == '"' || p.src[p.pos] == '\'') {
				q := p.src[p.pos]
				end := bytes.IndexByte(p.src[p.pos+1:], q)
				if end < 0 {
					return nil, false, p.errAt(aStart, fmt.Sprintf("the value of %s is not closed with %c", name, q))
				}
				value = string(p.src[p.pos+1 : p.pos+1+end])
				p.pos += end + 2
			} else {
				vStart := p.pos
				for p.pos < len(p.src) && !isSpace(p.src[p.pos]) && p.src[p.pos] != '>' {
					p.pos++
				}
				value = string(p.src[vStart:p.pos])
			}
		}
		if _, dup := n.Attr(name); dup {
			return nil, false, &Error{aLine, aCol, fmt.Sprintf("<%s> has the attribute %s twice", n.Tag, name)}
		}
		n.Attrs = append(n.Attrs, Attr{Name: name, Value: value, Line: aLine, Col: aCol})
	}
}

// rawContent takes everything up to n's closing tag as n's content. A
// nested element of the same name must be closed first, comments and CDATA
// sections are skipped whole, as MJML's parser does.
func (p *parser) rawContent(n *Node) error {
	start := p.pos
	depth := 0
	open := "<" + n.Tag
	closing := "</" + n.Tag
	for i := p.pos; i < len(p.src); {
		rest := p.src[i:]
		switch {
		case bytes.HasPrefix(rest, []byte("<!--")):
			end := bytes.Index(rest[4:], []byte("-->"))
			if end < 0 {
				return p.errAt(i, "comment is not closed")
			}
			i += 4 + end + 3
			continue
		case bytes.HasPrefix(rest, []byte("<![CDATA[")):
			end := bytes.Index(rest, []byte("]]>"))
			if end < 0 {
				return p.errAt(i, "CDATA section is not closed")
			}
			i += end + 3
			continue
		case hasFoldPrefix(rest, closing) && tagEnds(rest, len(closing)):
			if depth > 0 {
				depth--
				i += len(closing)
				continue
			}
			j := i + len(closing)
			for j < len(p.src) && isSpace(p.src[j]) {
				j++
			}
			if j >= len(p.src) || p.src[j] != '>' {
				return p.errAt(i, fmt.Sprintf("closing tag </%s> is not closed with '>'", n.Tag))
			}
			n.Content = trim(string(p.src[start:i]))
			p.pos = j + 1
			return nil
		case hasFoldPrefix(rest, open) && tagEnds(rest, len(open)):
			// A nested element of the same name, unless it closes itself.
			if end := tagClose(rest); end > 0 && rest[end-1] != '/' {
				depth++
			}
		}
		_, size := utf8.DecodeRune(rest)
		i += size
	}
	return &Error{n.Line, n.Col, fmt.Sprintf("<%s> is never closed", n.Tag)}
}

// tagClose returns the offset of the '>' that ends the tag at the start of
// b, skipping quoted attribute values, or -1.
func tagClose(b []byte) int {
	var quote byte
	for i, c := range b {
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'':
			quote = c
		case c == '>':
			return i
		}
	}
	return -1
}

func hasFoldPrefix(b []byte, prefix string) bool {
	return len(b) >= len(prefix) && strings.EqualFold(string(b[:len(prefix)]), prefix)
}

// tagEnds reports whether the name in b ends at offset i.
func tagEnds(b []byte, i int) bool {
	return i >= len(b) || isSpace(b[i]) || b[i] == '>' || b[i] == '/'
}

func trim(s string) string {
	return strings.TrimFunc(s, func(r rune) bool {
		return r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == '\f' || r == '\v' || r == 0xFEFF || r == 0xA0
	})
}

func (p *parser) where(off int) (line, col int) {
	lo, hi := 0, len(p.lines)-1
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if p.lines[mid] <= off {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	return lo + 1, utf8.RuneCount(p.src[p.lines[lo]:off]) + 1
}

func (p *parser) errAt(off int, msg string) error {
	line, col := p.where(off)
	return &Error{line, col, msg}
}
