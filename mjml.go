// Package mjml compiles MJML 4 templates into email HTML.
//
// It covers the common subset of MJML 4: mj-head with mj-title, mj-preview,
// mj-attributes, mj-font, mj-style and mj-breakpoint, and in mj-body the
// layout (mj-wrapper, mj-section, mj-group, mj-column) with mj-text,
// mj-button, mj-image, mj-divider, mj-spacer, mj-table, mj-social and
// mj-raw. The HTML follows MJML 4.15.3's own
// templates: nested tables, column widths with media queries, conditional
// comments for Outlook and the hidden preview text. Anything outside the
// subset, and any attribute a component does not take, is an *Error naming
// its line and column; nothing is dropped silently.
//
//	res, err := mjml.Compile(src, mjml.Options{})
//	var e *mjml.Error
//	if errors.As(err, &e) {
//		// show e.Line, e.Col and e.Msg next to the template
//	}
//
// Result.Text is a plain-text alternative for the email's text/plain part.
// Compile does no I/O: there is no mj-include, and fonts are only linked.
package mjml

import (
	"errors"
	"fmt"
	"html"
	"regexp"
	"strings"

	"github.com/remisb/mjml-mini/internal/parse"
	"github.com/remisb/mjml-mini/internal/render"
)

// Options change how a template compiles. The zero value compiles as the
// MJML command-line tool does, except that comments are dropped.
type Options struct {
	// Fonts maps a font name to the URL of its stylesheet. A font named in
	// the body's font-family styles is linked from the page's head. Nil
	// means MJML's defaults (Open Sans, Droid Sans, Lato, Roboto and Ubuntu
	// from Google Fonts); an empty map links none. mj-font adds to either.
	Fonts map[string]string
	// Minify removes the indentation and the whitespace between tags that
	// MJML's templates leave in the HTML.
	Minify bool
	// KeepComments keeps the template's comments in the HTML, as MJML does
	// by default.
	KeepComments bool
}

// Result is a compiled template.
type Result struct {
	// HTML is the email's HTML document.
	HTML string
	// Text is a plain-text alternative: the text of the body's mj-text,
	// mj-button and mj-table contents in order, a blank line between them,
	// with paragraphs, list items and table rows on lines of their own and
	// links written as "text (url)".
	Text string
	// Title is mj-title's text and Preview mj-preview's, with entities
	// decoded and tags removed; both are "" when absent.
	Title, Preview string
}

// Error is a problem in a template, at a 1-based line and column (counted
// in characters).
type Error struct {
	Line, Col int
	Msg       string
}

func (e *Error) Error() string { return fmt.Sprintf("mjml: line %d, col %d: %s", e.Line, e.Col, e.Msg) }

// Compile compiles an MJML document. Errors are *Error.
func Compile(src []byte, opts Options) (Result, error) {
	root, err := parse.Parse(src)
	if err != nil {
		return Result{}, wrap(err)
	}
	out, err := render.Render(root, render.Options{Fonts: opts.Fonts, KeepComments: opts.KeepComments})
	if err != nil {
		return Result{}, wrap(err)
	}
	h := out.HTML
	if opts.Minify {
		h = render.Minify(h)
	}
	return Result{
		HTML:    h,
		Text:    out.Text,
		Title:   plain(out.Title),
		Preview: plain(out.Preview),
	}, nil
}

func wrap(err error) error {
	var pe *parse.Error
	if errors.As(err, &pe) {
		return &Error{Line: pe.Line, Col: pe.Col, Msg: pe.Msg}
	}
	return &Error{Line: 1, Col: 1, Msg: err.Error()}
}

var tags = regexp.MustCompile(`<[^>]*>`)

func plain(s string) string {
	return strings.Join(strings.Fields(html.UnescapeString(tags.ReplaceAllString(s, ""))), " ")
}
