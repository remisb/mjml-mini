package mjml

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/net/html"

	"github.com/remisb/mjml-mini/internal/css"
)

var update = flag.Bool("update", false, "rewrite testdata/*.golden.html from mjml-mini's output")

// fixtureOptions compile fixtures as scripts/fixtures.sh runs MJML: with
// comments kept, its default.
var fixtureOptions = Options{KeepComments: true}

func fixtures(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob("testdata/*.mjml")
	if err != nil || len(files) == 0 {
		t.Fatalf("no fixtures: %v", err)
	}
	return files
}

// TestFidelity compiles every fixture and compares the HTML with what the
// official compiler made of it (testdata/*.official.html, written by
// scripts/fixtures.sh). Both are read with x/net/html into a stream of tags,
// text and conditional comments, whose contents are read the same way; the
// streams must be equal in elements, the attributes listed in compared and
// every inline style property, not in bytes or whitespace.
func TestFidelity(t *testing.T) {
	identical := 0
	for _, f := range fixtures(t) {
		name := strings.TrimSuffix(filepath.Base(f), ".mjml")
		t.Run(name, func(t *testing.T) {
			src, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			want, err := os.ReadFile(filepath.Join("testdata", name+".official.html"))
			if err != nil {
				t.Fatalf("%v; run scripts/fixtures.sh", err)
			}
			res, err := Compile(src, fixtureOptions)
			if err != nil {
				t.Fatal(err)
			}
			if res.HTML == string(want) {
				identical++
			}
			compareStreams(t, stream(string(want)), stream(res.HTML))
		})
	}
	t.Logf("%d fixtures byte-identical to MJML's output", identical)
}

// TestGolden pins mjml-mini's own output, the HTML and the text
// alternative, so a change to either shows up as a diff to review. Run go test -run TestGolden -update to rewrite them.
func TestGolden(t *testing.T) {
	for _, f := range fixtures(t) {
		name := strings.TrimSuffix(filepath.Base(f), ".mjml")
		t.Run(name, func(t *testing.T) {
			src, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			res, err := Compile(src, fixtureOptions)
			if err != nil {
				t.Fatal(err)
			}
			for ext, got := range map[string]string{".golden.html": res.HTML, ".golden.txt": res.Text} {
				golden := filepath.Join("testdata", name+ext)
				if *update {
					if err := os.WriteFile(golden, []byte(got), 0o644); err != nil {
						t.Fatal(err)
					}
					continue
				}
				want, err := os.ReadFile(golden)
				if err != nil {
					t.Fatalf("%v; run go test -run TestGolden -update", err)
				}
				if got != string(want) {
					t.Errorf("output differs from %s; run go test -run TestGolden -update and review the diff", golden)
				}
			}
		})
	}
}

// compared are the attributes whose values must match. Others (cellpadding,
// xmlns and the like) are fixed text in both compilers' templates.
var compared = map[string]bool{
	"align": true, "alt": true, "background": true, "bgcolor": true, "class": true, "dir": true,
	"height": true, "href": true, "lang": true, "role": true, "src": true, "title": true,
	"valign": true, "width": true,
}

// stream reads an HTML document into comparable tokens.
func stream(doc string) []string {
	var out []string
	z := html.NewTokenizer(strings.NewReader(doc))
	for {
		tt := z.Next()
		switch tt {
		case html.ErrorToken:
			return out
		case html.StartTagToken, html.SelfClosingTagToken:
			tok := z.Token()
			var b strings.Builder
			b.WriteString("<" + tok.Data)
			for _, a := range tok.Attr {
				switch {
				case a.Key == "style":
					for _, d := range css.Declarations(a.Val) {
						b.WriteString(" " + d.Prop + ":" + d.Value + ";")
					}
				case compared[a.Key] && a.Val != "":
					b.WriteString(" " + a.Key + "=" + a.Val)
				}
			}
			out = append(out, b.String()+">")
		case html.EndTagToken:
			out = append(out, "</"+z.Token().Data+">")
		case html.TextToken:
			// Raw text such as <noscript>'s holds markup; the space between
			// its tags is not content.
			text := strings.ReplaceAll(strings.Join(strings.Fields(string(z.Text())), " "), "> <", "><")
			if text != "" {
				out = append(out, "text: "+text)
			}
		case html.CommentToken:
			out = append(out, comment(string(z.Token().Data))...)
		case html.DoctypeToken:
			out = append(out, "<!doctype "+string(z.Token().Data)+">")
		}
	}
}

// comment reads a conditional comment's contents as HTML, so the tables
// Outlook alone sees are compared too.
func comment(data string) []string {
	switch {
	case strings.HasPrefix(data, "[if ") && strings.HasSuffix(data, "<![endif]"):
		cond, inner, _ := strings.Cut(data, "]>")
		inner = strings.TrimSuffix(inner, "<![endif]")
		return append(append([]string{"if " + strings.TrimPrefix(cond, "[if ")}, stream(inner)...), "endif")
	case strings.HasPrefix(data, "[if ") && strings.HasSuffix(data, "]><!"):
		return []string{"if-revealed " + strings.TrimSuffix(strings.TrimPrefix(data, "[if "), "]><!")}
	case data == "<![endif]":
		return []string{"endif-revealed"}
	}
	return []string{"comment: " + strings.Join(strings.Fields(data), " ")}
}

func compareStreams(t *testing.T, want, got []string) {
	t.Helper()
	n := min(len(want), len(got))
	for i := range n {
		if want[i] != got[i] {
			t.Errorf("token %d differs:\nMJML:\n%s\nmjml-mini:\n%s", i, context(want, i), context(got, i))
			return
		}
	}
	if len(want) != len(got) {
		t.Errorf("MJML has %d tokens, mjml-mini %d; first extra:\nMJML:\n%s\nmjml-mini:\n%s", len(want), len(got), context(want, n), context(got, n))
	}
}

func context(s []string, i int) string {
	lo, hi := max(0, i-3), min(len(s), i+4)
	var b strings.Builder
	for k := lo; k < hi; k++ {
		mark := "   "
		if k == i {
			mark = ">> "
		}
		b.WriteString(mark + s[k] + "\n")
	}
	return b.String()
}
