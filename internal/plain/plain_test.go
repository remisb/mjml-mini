package plain

import "testing"

func TestText(t *testing.T) {
	tests := []struct{ in, want string }{
		{"Hello <b>world</b>!", "Hello world!"},
		{"<p>One</p><p>Two</p>", "One\n\nTwo"},
		{"line<br/>next<br>last", "line\nnext\nlast"},
		{"  spread \n  over\tlines  ", "spread over lines"},
		{`See <a href="https://example.com/a?x=1&amp;y=2">the page</a>.`, "See the page (https://example.com/a?x=1&y=2)."},
		{`<a href="https://example.com">https://example.com</a>`, "https://example.com"},
		{`Mail <a href="mailto:info@example.lt">info@example.lt</a>`, "Mail info@example.lt"},
		{`<a href="#top">Top</a> <a href="">empty</a>`, "Top empty"},
		{`<a href="https://example.com/i"><img src="i.png"></a>`, "https://example.com/i"},
		{"<ul><li>a</li><li>b</li></ul>after", "- a\n- b\n\nafter"},
		{"<style>p { color: red }</style>Text", "Text"},
		{"Ačiū &amp; iki &ndash; &#8202;greito", "Ačiū & iki – greito"},
		{"<tr><th>Item</th><th>Qty</th></tr><tr><td>Ticket</td><td>2</td></tr>", "Item | Qty\nTicket | 2"},
		{"<pre>a\n  b</pre>", "a\n  b"},
		{"<!-- hidden -->shown", "shown"},
		{"if a < b and c > d", "if a < b and c > d"},
	}
	for _, tt := range tests {
		if got := Text(tt.in); got != tt.want {
			t.Errorf("Text(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestLink(t *testing.T) {
	if got := Link("Pay <b>now</b>", "https://example.com/pay"); got != "Pay now (https://example.com/pay)" {
		t.Errorf("got %q", got)
	}
	if got := Link("No link", ""); got != "No link" {
		t.Errorf("got %q", got)
	}
}
