package render

import (
	"fmt"
	"slices"
	"strings"

	"github.com/remisb/mjml-mini/internal/parse"
)

// validate checks the document before anything renders, as MJML's strict
// validation does, and refuses what mjml-mini would otherwise drop: an
// element it does not compile, a child its parent does not take, an
// attribute its element does not take or a value of the wrong type.
func validate(root *parse.Node) error {
	if err := checkAttrs(root, map[string]string{"lang": "string", "dir": "string", "owa": "string"}, false); err != nil {
		return err
	}
	var head, body *parse.Node
	for _, ch := range root.Children {
		if ch.Comment {
			continue
		}
		if ch.Text {
			return textIn(ch, "mjml")
		}
		switch ch.Tag {
		case "mj-head":
			if head != nil {
				return errAt(ch, "a document has one <mj-head>")
			}
			head = ch
			if err := checkAttrs(ch, nil, false); err != nil {
				return err
			}
		case "mj-body":
			if body != nil {
				return errAt(ch, "a document has one <mj-body>")
			}
			body = ch
		case "mj-raw":
			if v, _ := ch.Attr("position"); v != "file-start" {
				return errAt(ch, `<mj-raw> directly inside <mjml> needs position="file-start"; put it in <mj-body> or <mj-head> otherwise`)
			}
			if err := checkAttrs(ch, kinds["mj-raw"].allowed, false); err != nil {
				return err
			}
		default:
			return notAllowed(ch, "mjml", []string{"mj-body", "mj-head", "mj-raw"})
		}
	}
	if body == nil {
		return errAt(root, "<mjml> has no <mj-body>")
	}
	if head != nil {
		if err := validateHead(head); err != nil {
			return err
		}
	}
	return validateBody(body)
}

// textIn refuses text found directly inside parent.
func textIn(ch *parse.Node, parent string) error {
	return errAt(ch, fmt.Sprintf("text is not allowed directly inside <%s>; put it in an mj-text", parent))
}

func errAt(n *parse.Node, msg string) error {
	return &parse.Error{Line: n.Line, Col: n.Col, Msg: msg}
}

func notAllowed(n *parse.Node, parent string, allowed []string) error {
	if _, ok := kinds[n.Tag]; !ok && !isHeadTag(n.Tag) {
		if unsupported[n.Tag] {
			return errAt(n, fmt.Sprintf("<%s> is not supported by mjml-mini", n.Tag))
		}
		return errAt(n, fmt.Sprintf("unknown element <%s>", n.Tag))
	}
	return errAt(n, fmt.Sprintf("<%s> cannot be used inside <%s>; it takes %s", n.Tag, parent, tagList(allowed)))
}

func isHeadTag(tag string) bool { _, ok := headTags[tag]; return ok }

func tagList(tags []string) string {
	if len(tags) == 0 {
		return "no elements"
	}
	out := make([]string, len(tags))
	for i, t := range tags {
		out[i] = "<" + t + ">"
	}
	return strings.Join(out, ", ")
}

// checkAttrs checks n's attributes against allowed, which maps each name to
// its MJML type. body components also take css-class and mj-class.
func checkAttrs(n *parse.Node, allowed map[string]string, body bool) error {
	for _, a := range n.Attrs {
		if body && (a.Name == "css-class" || a.Name == "mj-class") {
			continue
		}
		typ, ok := allowed[a.Name]
		if !ok {
			return &parse.Error{Line: a.Line, Col: a.Col, Msg: fmt.Sprintf("<%s> does not take the attribute %s", n.Tag, a.Name)}
		}
		if !validValue(typ, a.Value) {
			return &parse.Error{Line: a.Line, Col: a.Col, Msg: fmt.Sprintf("<%s> %s=%q is not valid: expected %s", n.Tag, a.Name, a.Value, expected(typ))}
		}
	}
	return nil
}

func noChildren(n *parse.Node) error {
	for _, ch := range n.Children {
		if ch.Text {
			return textIn(ch, n.Tag)
		}
		if !ch.Comment {
			return errAt(ch, fmt.Sprintf("<%s> cannot be used inside <%s>", ch.Tag, n.Tag))
		}
	}
	return nil
}

func validateHead(head *parse.Node) error {
	allowed := []string{"mj-attributes", "mj-breakpoint", "mj-font", "mj-preview", "mj-raw", "mj-style", "mj-title"}
	for _, ch := range head.Children {
		if ch.Comment {
			continue
		}
		if ch.Text {
			return textIn(ch, "mj-head")
		}
		attrs, ok := headTags[ch.Tag]
		if !ok {
			return notAllowed(ch, "mj-head", allowed)
		}
		if err := checkAttrs(ch, attrs, false); err != nil {
			return err
		}
		switch ch.Tag {
		case "mj-attributes":
			if err := validateAttributes(ch); err != nil {
				return err
			}
			continue
		case "mj-breakpoint":
			if _, ok := ch.Attr("width"); !ok {
				return errAt(ch, "<mj-breakpoint> needs a width")
			}
			if ch.Content != "" {
				return errAt(ch, "<mj-breakpoint> takes no content; set its width")
			}
		case "mj-font":
			_, hasName := ch.Attr("name")
			_, hasHref := ch.Attr("href")
			if !hasName || !hasHref {
				return errAt(ch, "<mj-font> needs a name and an href")
			}
		case "mj-style":
			if v, _ := ch.Attr("inline"); v == "inline" {
				return errAt(ch, `<mj-style inline="inline"> is not supported by mjml-mini: it does not inline CSS; write the styles on the elements`)
			}
		}
		if err := noChildren(ch); err != nil {
			return err
		}
	}
	return nil
}

// validateAttributes checks mj-attributes: per-tag defaults must be
// attributes that tag takes; mj-all and mj-class may set any attribute some
// component takes, since they apply to several.
func validateAttributes(n *parse.Node) error {
	for _, ch := range n.Children {
		if ch.Comment {
			continue
		}
		if ch.Text {
			return textIn(ch, n.Tag)
		}
		switch ch.Tag {
		case "mj-all":
			if err := checkAnyAttrs(ch, ""); err != nil {
				return err
			}
			if err := noChildren(ch); err != nil {
				return err
			}
		case "mj-class":
			if v, ok := ch.Attr("name"); !ok || v == "" {
				return errAt(ch, "<mj-class> needs a name")
			}
			if err := checkAnyAttrs(ch, "name"); err != nil {
				return err
			}
			for _, gc := range ch.Children {
				if gc.Comment {
					continue
				}
				if gc.Text {
					return textIn(gc, ch.Tag)
				}
				if err := checkDefaults(gc); err != nil {
					return err
				}
			}
		default:
			if err := checkDefaults(ch); err != nil {
				return err
			}
		}
	}
	return nil
}

func checkDefaults(n *parse.Node) error {
	k, ok := kinds[n.Tag]
	if !ok || n.Tag == "mj-raw" {
		if unsupported[n.Tag] {
			return errAt(n, fmt.Sprintf("<%s> is not supported by mjml-mini", n.Tag))
		}
		return errAt(n, fmt.Sprintf("<mj-attributes> cannot set defaults for <%s>", n.Tag))
	}
	for _, a := range n.Attrs {
		if a.Name == "mj-class" {
			return &parse.Error{Line: a.Line, Col: a.Col, Msg: "mj-class cannot be set as a default"}
		}
	}
	if err := checkAttrs(n, k.allowed, true); err != nil {
		return err
	}
	return noChildren(n)
}

// checkAnyAttrs accepts any attribute that some component takes.
func checkAnyAttrs(n *parse.Node, skip string) error {
	for _, a := range n.Attrs {
		if a.Name == skip || a.Name == "css-class" {
			continue
		}
		known := false
		for tag, k := range kinds {
			if _, ok := k.allowed[a.Name]; ok && tag != "mj-raw" {
				known = true
				break
			}
		}
		if !known {
			return &parse.Error{Line: a.Line, Col: a.Col, Msg: fmt.Sprintf("no component takes the attribute %s", a.Name)}
		}
	}
	return nil
}

func validateBody(n *parse.Node) error {
	k := kinds[n.Tag]
	if err := checkAttrs(n, k.allowed, true); err != nil {
		return err
	}
	for _, ch := range n.Children {
		if ch.Comment {
			continue
		}
		if ch.Text {
			return textIn(ch, n.Tag)
		}
		if _, ok := kinds[ch.Tag]; !ok || !slices.Contains(k.children, ch.Tag) {
			return notAllowed(ch, n.Tag, k.children)
		}
		if err := validateBody(ch); err != nil {
			return err
		}
	}
	return nil
}
