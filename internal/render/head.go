package render

import (
	"strings"

	"github.com/remisb/mjml-mini/internal/css"
	"github.com/remisb/mjml-mini/internal/parse"
)

// Short names for the arithmetic MJML does in JavaScript.
var (
	num          = css.Num
	parseInt     = css.ParseInt
	parseFloat   = css.ParseFloat
	cssShorthand = css.Shorthand
	cssBorder    = css.Border
)

// handleHead runs mj-head's children in order, as MJML's head components'
// handlers do. validate has checked them already.
func (d *doc) handleHead(head *parse.Node) error {
	for _, ch := range head.Children {
		switch {
		case ch.Comment:
			if d.opts.KeepComments {
				d.headRaw = append(d.headRaw, ch.Content)
			}
		case ch.Tag == "mj-attributes":
			d.handleAttributes(ch)
		case ch.Tag == "mj-breakpoint":
			d.breakpoint, _ = ch.Attr("width")
		case ch.Tag == "mj-font":
			name, _ := ch.Attr("name")
			href, _ := ch.Attr("href")
			d.addFont(name, href)
		case ch.Tag == "mj-preview":
			d.preview = ch.Content
		case ch.Tag == "mj-title":
			d.title = ch.Content
		case ch.Tag == "mj-style":
			d.styles = append(d.styles, ch.Content)
		case ch.Tag == "mj-raw":
			d.headRaw = append(d.headRaw, ch.Content)
		}
	}
	return nil
}

func attrMap(n *parse.Node, skip string) map[string]string {
	m := map[string]string{}
	for _, a := range n.Attrs {
		if a.Name != skip {
			m[a.Name] = a.Value
		}
	}
	return m
}

// handleAttributes stores mj-attributes' defaults: per tag, for every tag
// (mj-all), and per mj-class with the defaults it gives its children's tags.
func (d *doc) handleAttributes(n *parse.Node) {
	for _, ch := range n.Children {
		if ch.Comment {
			continue
		}
		if ch.Tag == "mj-class" {
			name, _ := ch.Attr("name")
			if d.classes[name] == nil {
				d.classes[name] = map[string]string{}
			}
			merge(d.classes[name], attrMap(ch, "name"))
			if d.classesDefault[name] == nil {
				d.classesDefault[name] = map[string]map[string]string{}
			}
			for _, gc := range ch.Children {
				if !gc.Comment {
					d.classesDefault[name][gc.Tag] = attrMap(gc, "")
				}
			}
			continue
		}
		if d.defaultAttrs[ch.Tag] == nil {
			d.defaultAttrs[ch.Tag] = map[string]string{}
		}
		merge(d.defaultAttrs[ch.Tag], attrMap(ch, ""))
	}
}

// skeleton is MJML's page around the body's HTML.
func (d *doc) skeleton(content string) string {
	var b strings.Builder
	if d.beforeDoctype != "" {
		b.WriteString(d.beforeDoctype + "\n")
	}
	b.WriteString(`<!doctype html>
<html lang="` + d.lang + `" dir="` + d.dir + `" xmlns="http://www.w3.org/1999/xhtml" xmlns:v="urn:schemas-microsoft-com:vml" xmlns:o="urn:schemas-microsoft-com:office:office">
  <head>
    <title>` + d.title + `</title>
    <!--[if !mso]><!-->
    <meta http-equiv="X-UA-Compatible" content="IE=edge">
    <!--<![endif]-->
    <meta http-equiv="Content-Type" content="text/html; charset=UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <style type="text/css">
      #outlook a { padding:0; }
      body { margin:0;padding:0;-webkit-text-size-adjust:100%;-ms-text-size-adjust:100%; }
      table, td { border-collapse:collapse;mso-table-lspace:0pt;mso-table-rspace:0pt; }
      img { border:0;height:auto;line-height:100%; outline:none;text-decoration:none;-ms-interpolation-mode:bicubic; }
      p { display:block;margin:13px 0; }
    </style>
    <!--[if mso]>
    <noscript>
    <xml>
    <o:OfficeDocumentSettings>
      <o:AllowPNG/>
      <o:PixelsPerInch>96</o:PixelsPerInch>
    </o:OfficeDocumentSettings>
    </xml>
    </noscript>
    <![endif]-->
    <!--[if lte mso 11]>
    <style type="text/css">
      .mj-outlook-group-fix { width:100% !important; }
    </style>
    <![endif]-->
    ` + d.fontTags(content) + `
    ` + d.mediaQueryTags() + `
    ` + d.componentStyles() + `
    ` + d.styleTags() + `
    ` + strings.Join(d.headRaw, "\n") + `
  </head>
  <body style="word-spacing:normal;`)
	if d.backgroundColor != "" {
		b.WriteString("background-color:" + d.backgroundColor + ";")
	}
	b.WriteString(`">
    ` + preview(d.preview) + `
    ` + content + `
  </body>
</html>
  `)
	return b.String()
}

func preview(content string) string {
	if content == "" {
		return ""
	}
	return `
    <div style="display:none;font-size:1px;color:#ffffff;line-height:1px;max-height:0px;max-width:0px;opacity:0;overflow:hidden;">` + content + `</div>
  `
}

// fontTags imports the fonts the body's inline styles name, as MJML's
// buildFontsTags does.
func (d *doc) fontTags(content string) string {
	var urls []string
	lower := strings.ToLower(content)
	for _, name := range d.fontNames {
		if usesFont(lower, strings.ToLower(name)) {
			urls = append(urls, d.fontURLs[name])
		}
	}
	if len(urls) == 0 {
		return ""
	}
	links := make([]string, len(urls))
	imports := make([]string, len(urls))
	for i, u := range urls {
		links[i] = `<link href="` + u + `" rel="stylesheet" type="text/css">`
		imports[i] = "@import url(" + u + ");"
	}
	return `
      <!--[if !mso]><!-->
        ` + strings.Join(links, "\n") + `
        <style type="text/css">
          ` + strings.Join(imports, "\n") + `
        </style>
      <!--<![endif]-->` + "\n" + `
    `
}

// usesFont reports whether a quoted attribute value in content holds
// "font-family:" followed by name, MJML's test for importing a font
// (`"[^"]*font-family:[^"]*name[^"]*"`, ignoring case).
func usesFont(content, name string) bool {
	for {
		i := strings.Index(content, "font-family:")
		if i < 0 {
			return false
		}
		start := strings.LastIndexByte(content[:i], '"')
		rest := content[i:]
		end := strings.IndexByte(rest, '"')
		if start >= 0 && end >= 0 && strings.Contains(rest[:end], name) {
			return true
		}
		content = content[i+len("font-family:"):]
	}
}

func (d *doc) mediaQueryTags() string {
	if len(d.mediaKeys) == 0 {
		return ""
	}
	base := make([]string, len(d.mediaKeys))
	thunderbird := make([]string, len(d.mediaKeys))
	owa := make([]string, len(d.mediaKeys))
	for i, k := range d.mediaKeys {
		base[i] = "." + k + " " + d.media[k]
		thunderbird[i] = ".moz-text-html ." + k + " " + d.media[k]
		owa[i] = "[owa] " + base[i]
	}
	owaTag := ""
	if d.owaDesktop {
		owaTag = "<style type=\"text/css\">\n" + strings.Join(owa, "\n") + "\n</style>"
	}
	return `
    <style type="text/css">
      @media only screen and (min-width:` + d.breakpoint + `) {
        ` + strings.Join(base, "\n") + `
      }
    </style>
    <style media="screen and (min-width:` + d.breakpoint + `)">
      ` + strings.Join(thunderbird, "\n") + `
    </style>
    ` + `
    ` + owaTag + `
  `
}

func (d *doc) componentStyles() string {
	if len(d.headStyleKeys) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("\n    <style type=\"text/css\">")
	for _, k := range d.headStyleKeys {
		b.WriteString("\n" + d.headStyles[k](d.breakpoint))
	}
	b.WriteString("\n    </style>")
	return b.String()
}

func (d *doc) styleTags() string {
	if len(d.styles) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(" \n    <style type=\"text/css\">")
	for _, s := range d.styles {
		b.WriteString("\n" + s)
	}
	b.WriteString("\n    </style>")
	return b.String()
}
