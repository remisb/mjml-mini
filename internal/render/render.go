// Package render turns a parsed MJML document into email HTML, following
// MJML 4.15.3's component templates: one file per component, each a port of
// that component's render method.
//
// The templates are kept with MJML's whitespace, and the output goes through
// the same two passes MJML's core makes (minifyOutlookConditionnals and
// mergeOutlookConditionnals), so the HTML, and the conditional comments
// Outlook reads, come out as MJML writes them.
package render

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/remisb/mjml-mini/internal/parse"
)

// Options are the parts of mjml.Options the renderer uses.
type Options struct {
	// Fonts maps font names to stylesheet URLs; nil means MJML's defaults.
	Fonts        map[string]string
	KeepComments bool
}

// Output is a compiled document.
type Output struct {
	HTML string
	// Title and Preview are mj-title's and mj-preview's contents as written.
	Title, Preview string
	// Text is the plain text of the body's mj-text, mj-button and mj-table
	// contents, in order, a blank line between them.
	Text string
}

// defaultFonts are MJML's, in its order.
var defaultFonts = [][2]string{
	{"Open Sans", "https://fonts.googleapis.com/css?family=Open+Sans:300,400,500,700"},
	{"Droid Sans", "https://fonts.googleapis.com/css?family=Droid+Sans:300,400,500,700"},
	{"Lato", "https://fonts.googleapis.com/css?family=Lato:300,400,500,700"},
	{"Roboto", "https://fonts.googleapis.com/css?family=Roboto:300,400,500,700"},
	{"Ubuntu", "https://fonts.googleapis.com/css?family=Ubuntu:300,400,500,700"},
}

// node is an element after mj-attributes and mj-class are applied.
type node struct {
	tag       string
	attrs     map[string]string
	children  []*node
	content   string
	line, col int
}

// doc is MJML's globalData: what the head declares and what the body's
// components add while they render.
type doc struct {
	opts Options

	breakpoint      string
	backgroundColor string
	title, preview  string
	styles          []string
	headRaw         []string
	texts           []string
	beforeDoctype   string
	lang, dir       string
	owaDesktop      bool

	fontNames []string
	fontURLs  map[string]string

	mediaKeys []string
	media     map[string]string

	headStyleKeys []string
	headStyles    map[string]func(breakpoint string) string

	defaultAttrs   map[string]map[string]string
	classes        map[string]map[string]string
	classesDefault map[string]map[string]map[string]string
}

// Render compiles a parsed document.
func Render(root *parse.Node, opts Options) (*Output, error) {
	if err := validate(root); err != nil {
		return nil, err
	}
	d := &doc{
		opts:           opts,
		breakpoint:     "480px",
		lang:           "und",
		dir:            "auto",
		fontURLs:       map[string]string{},
		media:          map[string]string{},
		headStyles:     map[string]func(string) string{},
		defaultAttrs:   map[string]map[string]string{},
		classes:        map[string]map[string]string{},
		classesDefault: map[string]map[string]map[string]string{},
	}
	if opts.Fonts == nil {
		for _, f := range defaultFonts {
			d.addFont(f[0], f[1])
		}
	} else {
		names := make([]string, 0, len(opts.Fonts))
		for name := range opts.Fonts {
			names = append(names, name)
		}
		slices.Sort(names)
		for _, name := range names {
			d.addFont(name, opts.Fonts[name])
		}
	}
	if v, ok := root.Attr("lang"); ok && v != "" {
		d.lang = v
	}
	if v, ok := root.Attr("dir"); ok && v != "" {
		d.dir = v
	}
	if v, _ := root.Attr("owa"); v == "desktop" {
		d.owaDesktop = true
	}

	var head, body *parse.Node
	var fileStart []string
	for _, ch := range root.Children {
		switch {
		case ch.Comment:
		case ch.Tag == "mj-head":
			head = ch
		case ch.Tag == "mj-body":
			body = ch
		case ch.Tag == "mj-raw":
			fileStart = append(fileStart, ch.Content)
		}
	}
	if head != nil {
		if err := d.handleHead(head); err != nil {
			return nil, err
		}
	}
	bodyNode, err := d.apply(body, "")
	if err != nil {
		return nil, err
	}
	content := d.newComp(bodyNode, "", nil, props{}).render()
	content = minifyOutlookConditionals(content)
	d.beforeDoctype = strings.Join(fileStart, "\n")
	html := mergeOutlookConditionals(d.skeleton(content))
	return &Output{HTML: html, Title: d.title, Preview: d.preview, Text: strings.Join(d.texts, "\n\n")}, nil
}

// addText adds a component's plain text to the text alternative.
func (d *doc) addText(s string) {
	if s != "" {
		d.texts = append(d.texts, s)
	}
}

func (d *doc) addFont(name, url string) {
	if _, ok := d.fontURLs[name]; !ok {
		d.fontNames = append(d.fontNames, name)
	}
	d.fontURLs[name] = url
}

func (d *doc) addMediaQuery(class string, width float64, unit string) {
	if _, ok := d.media[class]; !ok {
		d.mediaKeys = append(d.mediaKeys, class)
	}
	w := num(width) + unit
	d.media[class] = "{ width:" + w + " !important; max-width: " + w + "; }"
}

func (d *doc) addHeadStyle(name string, fn func(string) string) {
	if _, ok := d.headStyles[name]; !ok {
		d.headStyleKeys = append(d.headStyleKeys, name)
	}
	d.headStyles[name] = fn
}

// apply resolves n's attributes as MJML's applyAttributes does: the
// mj-attributes defaults for its tag, then its mj-classes (later ones win,
// css-class values add up), then the defaults the nearest mj-class above it
// declares for its tag, then what it says itself.
func (d *doc) apply(n *parse.Node, parentClass string) (*node, error) {
	out := &node{tag: n.Tag, content: n.Content, line: n.Line, col: n.Col, attrs: map[string]string{}}
	if n.Comment {
		if !d.opts.KeepComments {
			return nil, nil
		}
		return out, nil
	}
	merge(out.attrs, d.defaultAttrs[n.Tag])
	mjClass, hasClass := n.Attr("mj-class")
	fromClasses := map[string]string{}
	for _, name := range strings.Split(mjClass, " ") {
		if name == "" {
			continue
		}
		vals, ok := d.classes[name]
		if !ok {
			return nil, d.errAttr(n, "mj-class", fmt.Sprintf("mj-class %q is not declared in mj-attributes", name))
		}
		prev := fromClasses["css-class"]
		merge(fromClasses, vals)
		if cls := vals["css-class"]; prev != "" && cls != "" {
			fromClasses["css-class"] = prev + " " + cls
		}
	}
	merge(out.attrs, fromClasses)
	for _, name := range strings.Split(parentClass, " ") {
		merge(out.attrs, d.classesDefault[name][n.Tag])
	}
	for _, a := range n.Attrs {
		if a.Name != "mj-class" {
			out.attrs[a.Name] = a.Value
		}
	}
	next := parentClass
	if hasClass {
		next = mjClass
	}
	for _, ch := range n.Children {
		c, err := d.apply(ch, next)
		if err != nil {
			return nil, err
		}
		if c != nil {
			out.children = append(out.children, c)
		}
	}
	return out, nil
}

func merge(dst, src map[string]string) {
	for k, v := range src {
		dst[k] = v
	}
}

func (d *doc) errAttr(n *parse.Node, name, msg string) error {
	for _, a := range n.Attrs {
		if a.Name == name {
			return &parse.Error{Line: a.Line, Col: a.Col, Msg: msg}
		}
	}
	return &parse.Error{Line: n.Line, Col: n.Col, Msg: msg}
}

// props are what a parent tells each child: its position among its
// siblings, how many of them are not raw, and whether it sits in a group.
type props struct {
	index, sibling, nonRaw int
	mobileWidth            bool
}

// comp is a component ready to render: its node, its final attributes and
// the width its parent gives it (MJML's context.containerWidth).
type comp struct {
	d     *doc
	n     *node
	k     *kind
	a     map[string]string
	width string
	props
}

func (d *doc) newComp(n *node, width string, passed map[string]string, p props) *comp {
	k := kinds[n.tag]
	a := map[string]string{}
	merge(a, k.defaults)
	merge(a, d.defaultAttrs["mj-all"])
	merge(a, passed)
	merge(a, n.attrs)
	for name, v := range a {
		if k.allowed[name] == "color" {
			a[name] = normalizeColor(v)
		}
	}
	return &comp{d: d, n: n, k: k, a: a, width: width, props: p}
}

func (c *comp) render() string { return c.k.render(c) }

// get returns an attribute and whether it is set.
func (c *comp) get(name string) (string, bool) {
	v, ok := c.a[name]
	return v, ok
}

// attr returns an attribute, or "" when it is not set.
func (c *comp) attr(name string) string { return c.a[name] }

// is reports whether an attribute is truthy as JavaScript sees it: set,
// not empty and not the boolean false.
func (c *comp) is(name string) bool {
	v, ok := c.a[name]
	return ok && v != "" && v != "false"
}

func (c *comp) childWidth() string {
	if c.k.childWidth == nil {
		return c.width
	}
	return c.k.childWidth(c)
}

// renderChildren renders c's children with the given renderer, passing
// attrs under each child's own, as MJML's renderChildren does.
func (c *comp) renderChildren(passed map[string]string, mobileWidth bool, renderer func(*comp) string) string {
	width := c.childWidth()
	nonRaw := 0
	for _, ch := range c.n.children {
		if !kinds[ch.tag].raw {
			nonRaw++
		}
	}
	var b strings.Builder
	for i, ch := range c.n.children {
		cc := c.d.newComp(ch, width, passed, props{index: i, sibling: len(c.n.children), nonRaw: nonRaw, mobileWidth: mobileWidth})
		if renderer == nil {
			b.WriteString(cc.render())
		} else {
			b.WriteString(renderer(cc))
		}
	}
	return b.String()
}

// shorthand is MJML's getShorthandAttrValue: the side's own attribute when
// set, else that side of the shorthand, else 0.
func (c *comp) shorthand(attr, side string) float64 {
	if v := c.attr(attr + "-" + side); v != "" {
		return parseInt(v)
	}
	v := c.attr(attr)
	if v == "" {
		return 0
	}
	return cssShorthand(v, side)
}

// border is MJML's getShorthandBorderValue.
func (c *comp) border(side, attr string) float64 {
	v := ""
	if side != "" {
		v = c.attr(attr + "-" + side)
	}
	if v == "" {
		v = c.attr(attr)
	}
	if v == "" {
		v = "0"
	}
	return cssBorder(v)
}

// boxWidths is MJML's getBoxWidths.
func (c *comp) boxWidths() (total, borders, paddings, box float64) {
	total = parseInt(c.width)
	paddings = c.shorthand("padding", "right") + c.shorthand("padding", "left")
	borders = c.border("right", "border") + c.border("left", "border")
	return total, borders, paddings, total - paddings - borders
}

// av is an HTML attribute or a style property; unset ones are left out,
// as MJML leaves out null and undefined values.
type av struct {
	name, value string
	set         bool
}

func lit(name, value string) av { return av{name, value, true} }

func unset(name string) av { return av{name: name} }

// p reads the attribute name into a property of the same name.
func (c *comp) p(name string) av { return c.pa(name, name) }

// pa reads the attribute attr into a property called name.
func (c *comp) pa(name, attr string) av {
	v, ok := c.a[attr]
	return av{name, v, ok}
}

// maybe is set when ok.
func maybe(name, value string, ok bool) av { return av{name, value, ok} }

// htmlAttrs writes attributes as MJML's htmlAttributes does: each set one
// as ` name="value"`.
func htmlAttrs(list ...av) string {
	var b strings.Builder
	for _, a := range list {
		if !a.set {
			continue
		}
		b.WriteString(" ")
		b.WriteString(a.name)
		b.WriteString(`="`)
		b.WriteString(strings.ReplaceAll(a.value, `"`, "&quot;"))
		b.WriteString(`"`)
	}
	return b.String()
}

// styles writes an inline style as MJML's styles does: `prop:value;` for
// each set property.
func styles(list ...av) string {
	var b strings.Builder
	for _, a := range list {
		if !a.set {
			continue
		}
		b.WriteString(a.name)
		b.WriteString(":")
		b.WriteString(a.value)
		b.WriteString(";")
	}
	return b.String()
}

func suffixClasses(classes, suffix string) string {
	if classes == "" {
		return ""
	}
	parts := strings.Split(classes, " ")
	for i, p := range parts {
		parts[i] = p + "-" + suffix
	}
	return strings.Join(parts, " ")
}

const (
	startConditional = "<!--[if mso | IE]>"
	endConditional   = "<![endif]-->"
)

// conditionalTag wraps content for Outlook alone, as MJML's helper does.
func conditionalTag(content string) string {
	return "\n    " + startConditional + "\n    " + content + "\n    " + endConditional + "\n  "
}

var (
	conditionalBlock = regexp.MustCompile(`(<!--\[if\s[^\]]+]>)([\s\S]*?)(<!\[endif]-->)`)
	spaceBetweenTags = regexp.MustCompile(`(?m)(^|>)(\s+)(<|$)`)
	spaceRuns        = regexp.MustCompile(`(?m)\s{2,}`)
	adjacentBlocks   = regexp.MustCompile(`(?m)(<!\[endif]-->\s*?<!--\[if mso \| IE]>)`)
)

// minifyOutlookConditionals removes the whitespace between tags inside
// conditional comments, as MJML does before building the page.
func minifyOutlookConditionals(s string) string {
	return conditionalBlock.ReplaceAllStringFunc(s, func(m string) string {
		g := conditionalBlock.FindStringSubmatch(m)
		inner := spaceBetweenTags.ReplaceAllString(g[2], "$1$3")
		inner = spaceRuns.ReplaceAllString(inner, " ")
		return g[1] + inner + g[3]
	})
}

// mergeOutlookConditionals joins a conditional comment that ends right
// where the next one starts.
func mergeOutlookConditionals(s string) string {
	return adjacentBlocks.ReplaceAllString(s, "")
}

// has reports whether an attribute is set.
func (c *comp) has(name string) bool {
	_, ok := c.a[name]
	return ok
}
