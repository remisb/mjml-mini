package mjml

import (
	"errors"
	"os"
	"strings"
	"testing"
)

func body(inner string) string {
	return "<mjml>\n<mj-body>\n" + inner + "\n</mj-body>\n</mjml>"
}

func column(inner string) string {
	return body("<mj-section><mj-column>\n" + inner + "\n</mj-column></mj-section>")
}

func TestErrors(t *testing.T) {
	tests := []struct {
		name      string
		src       string
		line, col int
		msg       string
	}{
		{"empty", "", 1, 1, "no <mjml> element"},
		{"wrong root", "<mj-body></mj-body>", 1, 1, "the root element is <mj-body>"},
		{"no body", "<mjml><mj-head></mj-head></mjml>", 1, 1, "<mjml> has no <mj-body>"},
		{"two bodies", "<mjml><mj-body></mj-body>\n<mj-body></mj-body></mjml>", 2, 1, "one <mj-body>"},
		{"unknown element", column("<mj-txt>x</mj-txt>"), 4, 1, "unknown element <mj-txt>"},
		{"unsupported", body("<mj-hero></mj-hero>"), 3, 1, "<mj-hero> is not supported"},
		{"include", body(`<mj-include path="x.mjml" />`), 3, 1, "<mj-include> is not supported"},
		{"hero in a wrapper", body("<mj-wrapper><mj-hero></mj-hero></mj-wrapper>"), 3, 13, "<mj-hero> is not supported"},
		{"text in a group", body("<mj-section><mj-group><mj-text>x</mj-text></mj-group></mj-section>"), 3, 23, "<mj-text> cannot be used inside <mj-group>"},
		{"unknown network attribute", column(`<mj-social><mj-social-element nam="x" /></mj-social>`), 4, 31, "does not take the attribute nam"},
		{"wrong parent", body("<mj-section><mj-text>x</mj-text></mj-section>"), 3, 13, "<mj-text> cannot be used inside <mj-section>"},
		{"column in body", body("<mj-column></mj-column>"), 3, 1, "<mj-column> cannot be used inside <mj-body>"},
		{"unknown attribute", column(`<mj-text colr="#fff">x</mj-text>`), 4, 10, "<mj-text> does not take the attribute colr"},
		{"bad unit", column(`<mj-text font-size="12pt">x</mj-text>`), 4, 10, `font-size="12pt" is not valid`},
		{"bad colour", column(`<mj-button background-color="none">x</mj-button>`), 4, 12, `background-color="none" is not valid`},
		{"bad enum", column(`<mj-text align="middle">x</mj-text>`), 4, 10, "expected one of left,right,center,justify"},
		{"bad boolean", column(`<mj-image src="a.png" fluid-on-mobile="yes" />`), 4, 23, "expected true or false"},
		{"too many paddings", column(`<mj-text padding="1px 2px 3px 4px 5px">x</mj-text>`), 4, 10, "padding="},
		{"duplicate attribute", column(`<mj-text color="#000" color="#fff">x</mj-text>`), 4, 23, "the attribute color twice"},
		{"stray text", body("<mj-section>hello</mj-section>"), 3, 13, "text is not allowed directly inside <mj-section>"},
		{"unclosed", body("<mj-section><mj-column>"), 4, 1, "closing tag </mj-body> does not match <mj-column>"},
		{"never closed", "<mjml><mj-body>", 1, 7, "<mj-body> is never closed"},
		{"raw never closed", column("<mj-text>x"), 4, 1, "<mj-text> is never closed"},
		{"unknown class", column(`<mj-text mj-class="nope">x</mj-text>`), 4, 10, `mj-class "nope" is not declared`},
		{"inline style", `<mjml><mj-head><mj-style inline="inline">p{}</mj-style></mj-head><mj-body></mj-body></mjml>`, 1, 16, "does not inline CSS"},
		{"unknown head element", `<mjml><mj-head><mj-text>x</mj-text></mj-head><mj-body></mj-body></mjml>`, 1, 16, "<mj-text> cannot be used inside <mj-head>"},
		{"default for unknown attribute", `<mjml><mj-head><mj-attributes><mj-text colr="red" /></mj-attributes></mj-head><mj-body></mj-body></mjml>`, 1, 40, "does not take the attribute colr"},
		{"mj-all with unknown attribute", `<mjml><mj-head><mj-attributes><mj-all fnt="x" /></mj-attributes></mj-head><mj-body></mj-body></mjml>`, 1, 39, "no component takes the attribute fnt"},
		{"font without href", `<mjml><mj-head><mj-font name="X" /></mj-head><mj-body></mj-body></mjml>`, 1, 16, "needs a name and an href"},
		{"raw at the root", `<mjml><mj-raw>x</mj-raw><mj-body></mj-body></mjml>`, 1, 7, `needs position="file-start"`},
		{"column counts characters", "<mjml>\n<mj-body>\n<!-- ąčę --> <mj-section></mj-section> <mj-foo/>\n</mj-body></mjml>", 3, 40, "unknown element <mj-foo>"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Compile([]byte(tt.src), Options{})
			var e *Error
			if !errors.As(err, &e) {
				t.Fatalf("got %v, want an *Error", err)
			}
			if e.Line != tt.line || e.Col != tt.col || !strings.Contains(e.Msg, tt.msg) {
				t.Errorf("got %d:%d %q, want %d:%d containing %q", e.Line, e.Col, e.Msg, tt.line, tt.col, tt.msg)
			}
			if !strings.HasPrefix(err.Error(), "mjml: line ") {
				t.Errorf("Error() = %q", err.Error())
			}
		})
	}
}

func TestTitleAndPreview(t *testing.T) {
	src := `<mjml><mj-head>
		<mj-title>Order &amp; <b>delivery</b></mj-title>
		<mj-preview>  Arrives   tomorrow &ndash; 9:00 </mj-preview>
	</mj-head><mj-body></mj-body></mjml>`
	res, err := Compile([]byte(src), Options{})
	if err != nil {
		t.Fatal(err)
	}
	if res.Title != "Order & delivery" {
		t.Errorf("Title = %q", res.Title)
	}
	if res.Preview != "Arrives tomorrow – 9:00" {
		t.Errorf("Preview = %q", res.Preview)
	}
	if !strings.Contains(res.HTML, "<title>Order &amp; <b>delivery</b></title>") {
		t.Error("the page's title is not mj-title as written")
	}
}

func TestComments(t *testing.T) {
	src, err := os.ReadFile("testdata/comments.mjml")
	if err != nil {
		t.Fatal(err)
	}
	res, err := Compile(src, Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []string{"head comment", "before the section", "in the column"} {
		if strings.Contains(res.HTML, c) {
			t.Errorf("comment %q kept without KeepComments", c)
		}
	}
	// A comment inside mj-text is part of its HTML.
	if !strings.Contains(res.HTML, "<!-- inside text -->") {
		t.Error("mj-text's content lost its comment")
	}
	kept, err := Compile(src, Options{KeepComments: true})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(kept.HTML, "<!-- in the column -->") {
		t.Error("KeepComments dropped a comment")
	}
}

func TestFonts(t *testing.T) {
	src := []byte(column(`<mj-text>Ubuntu by default</mj-text><mj-text font-family="Brand, Arial">Brand</mj-text>`))
	googleUbuntu := "https://fonts.googleapis.com/css?family=Ubuntu:300,400,500,700"
	tests := []struct {
		name      string
		fonts     map[string]string
		want, not []string
	}{
		{"defaults", nil, []string{googleUbuntu}, []string{"brand.css"}},
		{"none", map[string]string{}, nil, []string{"<link", "@import"}},
		{
			"own",
			map[string]string{"Brand": "https://example.com/brand.css", "Unused": "https://example.com/unused.css"},
			[]string{`<link href="https://example.com/brand.css"`, "@import url(https://example.com/brand.css);"},
			[]string{googleUbuntu, "unused.css"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := Compile(src, Options{Fonts: tt.fonts})
			if err != nil {
				t.Fatal(err)
			}
			for _, w := range tt.want {
				if !strings.Contains(res.HTML, w) {
					t.Errorf("missing %q", w)
				}
			}
			for _, n := range tt.not {
				if strings.Contains(res.HTML, n) {
					t.Errorf("unexpected %q", n)
				}
			}
		})
	}
}

// TestMinify checks that minified output reads as the same document.
func TestMinify(t *testing.T) {
	for _, f := range fixtures(t) {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		full, err := Compile(src, fixtureOptions)
		if err != nil {
			t.Fatal(err)
		}
		opts := fixtureOptions
		opts.Minify = true
		small, err := Compile(src, opts)
		if err != nil {
			t.Fatal(err)
		}
		if len(small.HTML) >= len(full.HTML)*9/10 {
			t.Errorf("%s: minified %d bytes of %d", f, len(small.HTML), len(full.HTML))
		}
		if strings.Contains(small.HTML, ">\n") {
			t.Errorf("%s: minified output keeps a newline after a tag", f)
		}
		t.Run(f, func(t *testing.T) { compareStreams(t, stream(full.HTML), stream(small.HTML)) })
	}
	res, err := Compile([]byte(column(`<mj-text><b>bold</b> <i>italic</i>
<a href="#">link</a></mj-text>`)), Options{Minify: true})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(res.HTML, "<b>bold</b> <i>italic</i> <a") {
		t.Errorf("minify joined inline elements: %s", res.HTML)
	}
}

func TestMinifyKeepsTextAngles(t *testing.T) {
	res, err := Compile([]byte(column("<mj-text>if a < b and c > d</mj-text>")), Options{Minify: true})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(res.HTML, "if a < b and c > d") {
		t.Error("minify changed text with angle brackets")
	}
}

func TestRawCSSClass(t *testing.T) {
	if _, err := Compile([]byte(column(`<mj-raw css-class="x"><p>hi</p></mj-raw>`)), Options{}); err != nil {
		t.Error(err)
	}
}

func TestTextOncePerComponent(t *testing.T) {
	res, err := Compile([]byte(body(`<mj-section><mj-column padding="8px"><mj-text>Once</mj-text></mj-column></mj-section>`)), Options{})
	if err != nil {
		t.Fatal(err)
	}
	if res.Text != "Once" {
		t.Errorf("Text = %q", res.Text)
	}
}
