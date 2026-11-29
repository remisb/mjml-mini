# mjml-mini

A Go compiler for [MJML](https://mjml.io) 4 email templates. It turns MJML
into the HTML MJML 4.15.3 writes (nested tables, column widths with media
queries, conditional comments for Outlook, the hidden preview text) and a
plain-text alternative, with the standard library alone: no Node, no
network, no I/O.

```bash
go get github.com/remisb/mjml-mini
```

## Usage

```go
import mjml "github.com/remisb/mjml-mini"

res, err := mjml.Compile(src, mjml.Options{})
if err != nil {
	var e *mjml.Error
	if errors.As(err, &e) {
		// e.Line, e.Col (1-based, in characters) and e.Msg, e.g.
		// 4:10 <mj-text> does not take the attribute colr
	}
	return err
}
send(res.Title, res.HTML, res.Text) // res.Preview holds mj-preview's text
```

`Result`:

| Field | What it holds |
|---|---|
| `HTML` | The email's HTML document. |
| `Text` | A plain-text alternative: the text of every `mj-text`, `mj-button` and `mj-table` in order, a blank line between them; paragraphs, list items and table rows on their own lines, links as `text (url)`. |
| `Title`, `Preview` | `mj-title`'s and `mj-preview`'s text, tags removed and entities decoded (for a subject line, say). |

`Options`:

| Field | Effect |
|---|---|
| `Fonts map[string]string` | Font name → stylesheet URL. A font named in the body's `font-family` styles is linked from the head. `nil` keeps MJML's defaults (Open Sans, Droid Sans, Lato, Roboto, Ubuntu from Google Fonts); an empty map links none. `mj-font` adds to either. |
| `Minify bool` | Removes the indentation and the whitespace between tags that MJML's templates leave; keeps the space between inline elements and the contents of `pre`, `textarea`, `script` and `style` (CSS whitespace is collapsed). |
| `KeepComments bool` | Keeps the template's comments in the HTML, as MJML does by default. |

Templates with placeholders: substitute HTML-escaped values first, then
compile. mjml-mini never decodes or re-encodes what a template writes in
attributes or in `mj-text`, so escaped values reach the HTML as they are.

## The subset

| Component | Notes |
|---|---|
| `mjml` | `lang`, `dir`, `owa="desktop"`. |
| `mj-head` | `mj-title`, `mj-preview`, `mj-attributes` (`mj-all`, `mj-class` with its child defaults, per-tag defaults), `mj-font`, `mj-style`, `mj-breakpoint`, `mj-raw`. |
| `mj-body` | `width`, `background-color`. |
| `mj-wrapper`, `mj-section` | Backgrounds (colour, image with VML for Outlook: size, position, repeat), borders, radius, padding, direction, `full-width`. |
| `mj-group`, `mj-column` | Widths in px or %, or shared evenly; gutters (`padding` with inner background and borders), vertical alignment. |
| `mj-text`, `mj-button`, `mj-image`, `mj-divider`, `mj-spacer`, `mj-table` | Every attribute MJML 4.15.3 takes. |
| `mj-social`, `mj-social-element` | Horizontal and vertical; MJML's built-in networks (`facebook`, `x`, `linkedin`, `instagram`…, each with `-noshare`) or your own `src`. |
| `mj-raw` | In the body, the head, or before the doctype with `position="file-start"`. |

Everything else is an `*mjml.Error` at its line and column, never dropped:
`mj-hero`, `mj-navbar`, `mj-accordion`, `mj-carousel`, `mj-include`,
`mj-html-attributes`, an attribute a component does not take, a value of the
wrong type (checked as MJML's strict validation checks it), a child its
parent does not take.

### Where it differs from MJML

- **Stricter.** What MJML's default (soft) validation lets through is an
  error here: unknown elements or attributes, invalid values, text directly
  inside a layout element, an `mj-class` that is not declared, a root
  `mj-raw` without `position="file-start"`, a duplicated attribute, an
  unclosed or mismatched tag.
- **No CSS inlining**: `mj-style inline="inline"` is an error.
- **No includes or file access**: `mj-include` is an error.
- **Comments are dropped** unless `KeepComments` is set.
- `Fonts` given as a map are linked in name order.
- An attribute value containing `"` is written as `&quot;`; MJML writes it
  as it is and breaks the attribute.
- `Minify` is mjml-mini's own whitespace removal, not html-minifier's.
- Line and column count characters (Unicode code points); editors counting
  UTF-16 units differ on characters outside the Basic Multilingual Plane.

## How fidelity is checked

`testdata/*.mjml` are fixtures, including a realistic Lithuanian order
confirmation (`transactional-lt.mjml`). Beside each, `*.official.html` is
the official compiler's output, made by `scripts/fixtures.sh` with
`mjml@4.15.3` (strict validation, no beautify).

- `TestFidelity` compiles each fixture and reads both outputs with
  `golang.org/x/net/html` into a stream of elements, the attributes that
  matter (`width`, `height`, `align`, `valign`, `bgcolor`, `background`,
  `href`, `src`, `alt`, `title`, `role`, `class`, `lang`, `dir`), every
  inline style property in order, the text, and the contents of Outlook's
  conditional comments read the same way. The streams must be equal;
  whitespace and bytes are not compared. (Today every fixture is also
  byte-identical, which the test logs.)
- `TestGolden` pins mjml-mini's own HTML and text (`*.golden.html`,
  `*.golden.txt`): run `go test -run TestGolden -update .` and review the
  diff.
- CI's fidelity job regenerates the official output with Node and fails if
  it differs from what is committed, so the oracles cannot drift from the
  pinned MJML.

```bash
scripts/check.sh            # format, lint, vet, tests: what CI's check job runs
scripts/fixtures.sh         # regenerate the official outputs (needs Node)
scripts/fixtures.sh --check
```

## Licence

MIT. The output follows MJML's templates; MJML is MIT-licensed by Mailjet
(see `NOTICE`).
