package parse

import (
	"strings"
	"testing"
)

func TestRawContent(t *testing.T) {
	src := `<mjml><mj-body><mj-section><mj-column>
<mj-text css-class=x>
  <p>a <!-- </mj-text> --> b</p><![CDATA[</mj-text>]]>
  <mj-text>nested</mj-text>
</mj-text>
<mj-image src='a "b".png' alt />
</mj-column></mj-section></mj-body></mjml>`
	root, err := Parse([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	col := root.Children[0].Children[0].Children[0]
	text := col.Children[0]
	want := "<p>a <!-- </mj-text> --> b</p><![CDATA[</mj-text>]]>\n  <mj-text>nested</mj-text>"
	if text.Content != want {
		t.Errorf("content = %q, want %q", text.Content, want)
	}
	if v, _ := text.Attr("css-class"); v != "x" {
		t.Errorf("unquoted value = %q", v)
	}
	img := col.Children[1]
	if v, _ := img.Attr("src"); v != `a "b".png` {
		t.Errorf("single-quoted value = %q", v)
	}
	if v, ok := img.Attr("alt"); !ok || v != "" {
		t.Errorf("empty attribute = %q, %v", v, ok)
	}
	if img.Line != 6 || img.Col != 1 {
		t.Errorf("image at %d:%d", img.Line, img.Col)
	}
}

func TestEntitiesKept(t *testing.T) {
	root, err := Parse([]byte(`<mjml><mj-body><mj-section><mj-column><mj-button href="?a=1&amp;b=2">x</mj-button></mj-column></mj-section></mj-body></mjml>`))
	if err != nil {
		t.Fatal(err)
	}
	b := root.Children[0].Children[0].Children[0].Children[0]
	if v, _ := b.Attr("href"); v != "?a=1&amp;b=2" {
		t.Errorf("href = %q", v)
	}
}

func TestDeclarationAndCase(t *testing.T) {
	root, err := Parse([]byte("\ufeff<?xml version=\"1.0\"?>\n<MJML><MJ-BODY></mj-body></mjml>"))
	if err != nil {
		t.Fatal(err)
	}
	if root.Tag != "mjml" || root.Children[0].Tag != "mj-body" {
		t.Errorf("tags not lower-cased: %s", root.Tag)
	}
}

func TestErrors(t *testing.T) {
	tests := []struct{ src, msg string }{
		{"<mjml>", "<mjml> is never closed"},
		{"<mjml></mj-body>", "does not match <mjml>"},
		{"<mjml></mjml></mjml>", "has no opening tag"},
		{"<mjml></mjml><mjml></mjml>", "a document has one <mjml>"},
		{"text<mjml></mjml>", "text outside the <mjml> element"},
		{`<mjml a="b></mjml>`, "is not closed with \""},
		{"<mjml><!-- x</mjml>", "comment is not closed"},
		{"<mjml><mj-text>", "<mj-text> is never closed"},
	}
	for _, tt := range tests {
		_, err := Parse([]byte(tt.src))
		if err == nil || !strings.Contains(err.Error(), tt.msg) {
			t.Errorf("Parse(%q) = %v, want %q", tt.src, err, tt.msg)
		}
	}
}

func TestNestedRawWithQuotedAngle(t *testing.T) {
	root, err := Parse([]byte(`<mjml><mj-text><mj-text title="a>b"/>x</mj-text></mjml>`))
	if err != nil {
		t.Fatal(err)
	}
	if got := root.Children[0].Content; got != `<mj-text title="a>b"/>x` {
		t.Errorf("content = %q", got)
	}
}
