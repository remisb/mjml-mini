# AGENTS.md

This file is for coding agents working **on** this repository. To **use** the
library, read `go doc .` and the README.

## What this is

A Go compiler for MJML 4 templates: `mjml.Compile(src, opts)` returns the
email's HTML, a plain-text alternative, the title and the preview text. It
covers the common subset of MJML 4 and reproduces the HTML MJML 4.15.3
writes; anything outside the subset is an `*mjml.Error` with a line and a
column, never dropped silently.

**One dependency, golang.org/x/net, and only tests use it.** The library
itself is the standard library; `.golangci.yml`'s depguard and
`scripts/check.sh` keep it so.

## Layout

| Path | Purpose |
|---|---|
| `mjml.go` | The public API: `Compile`, `Options`, `Result`, `Error`. Everything else is internal. |
| `internal/parse` | The tokenizer for MJML's XML-like syntax. The elements in `RawTags` keep their contents as raw HTML up to their closing tag; everything else becomes nodes. Text outside raw elements is kept as `Text` nodes for validation to refuse. |
| `internal/render` | One file per component, each a port of that component's `render` in MJML 4.15.3 (`node_modules/mjml-<name>/lib/index.js`). `spec.go` holds every component's allowed attributes, defaults and children; `validate.go` checks a document against it before anything renders; `render.go` is MJML's core (attribute merging, `renderChildren`, the two conditional-comment passes); `head.go` the head components and the page skeleton; `minify.go` `Options.Minify`. |
| `internal/plain` | The text alternative: the HTML of mj-text, mj-button and mj-table as lines of text, links as `text (url)`. The renderer calls it as each of those renders, so the text follows the document's order. |
| `internal/css` | JavaScript's `parseInt`, `parseFloat` and number printing, MJML's `widthParser`, `shorthandParser` and `borderParser`. |
| `testdata/*.mjml` | Fixtures. Beside each, `*.official.html` is the official compiler's output (`scripts/fixtures.sh`) and `*.golden.html` and `*.golden.txt` mjml-mini's own HTML and text. |

## Commands

```bash
scripts/check.sh                       # what CI's check job runs; prints "ok" or the failures
scripts/fixtures.sh                    # regenerate testdata/*.official.html (needs Node)
scripts/fixtures.sh --check            # fail if they are out of date (CI's fidelity job)
go test -run TestGolden -update .      # rewrite testdata/*.golden.html and *.golden.txt, then review both diffs
go test -run TestFidelity/columns -v . # one fixture against MJML
```

## Invariants

1. **Templates keep MJML's whitespace.** Each component's Go template is
   MJML's template literal with its newlines and indentation, so the output
   is byte-identical to MJML's where nothing differs (`TestFidelity` logs
   how many fixtures are). The comparison itself is by structure, not
   bytes, but keeping the whitespace makes any difference easy to diff.
2. **Arithmetic is JavaScript's.** Widths go through `css.ParseInt`,
   `css.ParseFloat` and `css.Num` in the order MJML computes them, so
   `550px / 3` prints `183.33333333333334px`. Go's constant folding is exact,
   so tests of these use variables.
3. **Unset is not empty.** MJML leaves out attributes and style properties
   that are `undefined`, but writes empty ones (`class=""`). `av.set` is
   that distinction; `comp.get`/`comp.has` read presence, `comp.is` reads
   JavaScript truthiness.
4. **Nothing is dropped.** A component, attribute or child outside the
   subset is an error at its position. Adding a component means its `kind`
   in `spec.go`, its file, fixtures and their official output.
5. **Fixtures are valid MJML.** `scripts/fixtures.sh` runs the official
   compiler with strict validation; a fixture it rejects is a bad fixture.

## Conventions

- Error messages name the element and say what to do when it isn't obvious;
  `mjml.Error.Error()` prefixes `mjml: line L, col C:`.
- Comments explain why, often naming the MJML source a line follows.
- Unicode in Go sources: write invisible or space characters as `\uXXXX`
  escapes, never as literal characters.
- Tests compare structure (`TestFidelity`) or pin our own bytes
  (`TestGolden`, reviewed on change).
