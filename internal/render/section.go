package render

import (
	"regexp"
	"strings"
)

// mj-section: mjml-section/lib/index.js. mj-wrapper reuses all of it but
// the way it wraps its children.

func sectionChildWidth(c *comp) string {
	_, _, _, box := c.boxWidths()
	return num(box) + "px"
}

func (c *comp) fullWidth() bool { return c.attr("full-width") == "full-width" }

func (c *comp) hasBackground() bool {
	_, ok := c.get("background-url")
	return ok
}

// sectionBackground is the background part of the section's styles.
func (c *comp) sectionBackground() []av {
	if c.is("background-url") {
		return []av{
			lit("background", c.backgroundShorthand()),
			lit("background-position", c.backgroundString()),
			c.p("background-repeat"),
			c.p("background-size"),
		}
	}
	return []av{c.pa("background", "background-color"), c.p("background-color")}
}

func (c *comp) sectionStyle(key string) string {
	bg := c.sectionBackground()
	full := c.fullWidth()
	switch key {
	case "tableFullwidth":
		var list []av
		if full {
			list = append(list, bg...)
		}
		return styles(append(list, lit("width", "100%"), c.p("border-radius"))...)
	case "table":
		var list []av
		if !full {
			list = append(list, bg...)
		}
		return styles(append(list, lit("width", "100%"), c.p("border-radius"))...)
	case "td":
		return styles(
			c.p("border"), c.p("border-bottom"), c.p("border-left"), c.p("border-right"), c.p("border-top"),
			c.p("direction"), lit("font-size", "0px"),
			c.p("padding"), c.p("padding-bottom"), c.p("padding-left"), c.p("padding-right"), c.p("padding-top"),
			c.p("text-align"),
		)
	case "div":
		var list []av
		if !full {
			list = append(list, bg...)
		}
		return styles(append(list, lit("margin", "0px auto"), c.p("border-radius"), lit("max-width", c.width))...)
	case "innerDiv":
		return styles(lit("line-height", "0"), lit("font-size", "0"))
	}
	return ""
}

func (c *comp) backgroundShorthand() string {
	parts := []string{c.attr("background-color")}
	if c.hasBackground() {
		parts = append(parts, "url('"+c.attr("background-url")+"')", c.backgroundString(), "/ "+c.attr("background-size"), c.attr("background-repeat"))
	}
	var kept []string
	for _, p := range parts {
		if p != "" {
			kept = append(kept, p)
		}
	}
	return strings.Join(kept, " ")
}

func (c *comp) backgroundString() string {
	x, y := c.backgroundPosition()
	return x + " " + y
}

func (c *comp) backgroundPosition() (x, y string) {
	x, y = c.parseBackgroundPosition()
	if v := c.attr("background-position-x"); v != "" {
		x = v
	}
	if v := c.attr("background-position-y"); v != "" {
		y = v
	}
	return x, y
}

func (c *comp) parseBackgroundPosition() (x, y string) {
	parts := strings.Split(c.attr("background-position"), " ")
	isY := func(v string) bool { return v == "top" || v == "bottom" }
	switch len(parts) {
	case 1:
		if isY(parts[0]) {
			return "center", parts[0]
		}
		return parts[0], "center"
	case 2:
		v1, v2 := parts[0], parts[1]
		if isY(v1) || v1 == "center" && (v2 == "left" || v2 == "right") {
			return v2, v1
		}
		return v1, v2
	}
	return "center", "top"
}

func renderSectionBefore(c *comp) string {
	return `
      <!--[if mso | IE]>
      <table
        ` + htmlAttrs(
		lit("align", "center"),
		lit("border", "0"),
		lit("cellpadding", "0"),
		lit("cellspacing", "0"),
		lit("class", suffixClasses(c.attr("css-class"), "outlook")),
		lit("role", "presentation"),
		lit("style", styles(lit("width", c.width))),
		lit("width", num(parseInt(c.width))),
		maybe("bgcolor", c.attr("background-color"), c.is("background-color")),
	) + `
      >
        <tr>
          <td style="line-height:0px;font-size:0px;mso-line-height-rule:exactly;">
      <![endif]-->
    `
}

const sectionAfter = `
      <!--[if mso | IE]>
          </td>
        </tr>
      </table>
      <![endif]-->
    `

func renderSectionChildren(c *comp) string {
	return `
      <!--[if mso | IE]>
        <tr>
      <![endif]-->
      ` + c.renderChildren(nil, false, func(ch *comp) string {
		if ch.k.raw {
			return ch.render()
		}
		return `
          <!--[if mso | IE]>
            <td
              ` + htmlAttrs(
			ch.p("align"),
			lit("class", suffixClasses(ch.attr("css-class"), "outlook")),
			lit("style", ch.k.tdOutlook(ch)),
		) + `
            >
          <![endif]-->
            ` + ch.render() + `
          <!--[if mso | IE]>
            </td>
          <![endif]-->
    `
	}) + `

      <!--[if mso | IE]>
        </tr>
      <![endif]-->
    `
}

var percentage = regexp.MustCompile(`^\d+(\.\d+)?%$`)

func renderSectionWithBackground(c *comp, content string) string {
	full := c.fullWidth()
	posX, posY := c.backgroundPosition()
	switch posX {
	case "left":
		posX = "0%"
	case "center":
		posX = "50%"
	case "right":
		posX = "100%"
	default:
		if !percentage.MatchString(posX) {
			posX = "50%"
		}
	}
	switch posY {
	case "top":
		posY = "0%"
	case "center":
		posY = "50%"
	case "bottom":
		posY = "100%"
	default:
		if !percentage.MatchString(posY) {
			posY = "0%"
		}
	}
	repeat := c.attr("background-repeat") == "repeat"
	vml := func(pos string, isX bool) string {
		if percentage.MatchString(pos) {
			decimal := parseInt(strings.TrimSuffix(pos, "%")) / 100
			if repeat {
				return num(decimal)
			}
			return num((-50 + decimal*100) / 100)
		}
		switch {
		case repeat && isX:
			return "0.5"
		case repeat:
			return "0"
		case isX:
			return "0"
		}
		return "-0.5"
	}
	originX, originY := vml(posX, true), vml(posY, false)
	vPosX, vPosY := originX, originY

	size := c.attr("background-size")
	var sizeAttrs []av
	switch {
	case size == "cover" || size == "contain":
		aspect := "atmost"
		if size == "cover" {
			aspect = "atleast"
		}
		sizeAttrs = []av{lit("size", "1,1"), lit("aspect", aspect)}
	case size != "auto":
		parts := strings.Split(size, " ")
		if len(parts) == 1 {
			sizeAttrs = []av{lit("size", size), lit("aspect", "atmost")}
		} else {
			sizeAttrs = []av{lit("size", strings.Join(parts, ","))}
		}
	}
	vmlType := "tile"
	if c.attr("background-repeat") == "no-repeat" {
		vmlType = "frame"
	}
	if size == "auto" {
		// Outlook cannot show an image at its own size in a frame.
		vmlType = "tile"
		originX, vPosX, originY, vPosY = "0.5", "0.5", "0", "0"
	}
	rectStyle := styles(lit("width", c.width))
	if full {
		rectStyle = styles(lit("mso-width-percent", "1000"))
	}
	fill := append([]av{
		lit("origin", originX+", "+originY),
		lit("position", vPosX+", "+vPosY),
		c.pa("src", "background-url"),
		c.pa("color", "background-color"),
		lit("type", vmlType),
	}, sizeAttrs...)
	return `
      <!--[if mso | IE]>
        <v:rect ` + htmlAttrs(
		lit("style", rectStyle),
		lit("xmlns:v", "urn:schemas-microsoft-com:vml"),
		lit("fill", "true"),
		lit("stroke", "false"),
	) + `>
        <v:fill ` + htmlAttrs(fill...) + ` />
        <v:textbox style="mso-fit-shape-to-text:true" inset="0,0,0,0">
      <![endif]-->
          ` + content + `
        <!--[if mso | IE]>
        </v:textbox>
      </v:rect>
    <![endif]-->
    `
}

func renderSectionBody(c *comp, children func(*comp) string) string {
	hasBg := c.hasBackground()
	class := c.pa("class", "css-class")
	bgURL := c.pa("background", "background-url")
	if c.fullWidth() {
		class = unset("class")
		bgURL = unset("background")
	}
	inner, innerEnd := "", ""
	if hasBg {
		inner = `<div ` + htmlAttrs(lit("style", c.sectionStyle("innerDiv"))) + `>`
		innerEnd = "</div>"
	}
	return `
      <div ` + htmlAttrs(class, lit("style", c.sectionStyle("div"))) + `>
        ` + inner + `
        <table
          ` + htmlAttrs(
		lit("align", "center"),
		bgURL,
		lit("border", "0"),
		lit("cellpadding", "0"),
		lit("cellspacing", "0"),
		lit("role", "presentation"),
		lit("style", c.sectionStyle("table")),
	) + `
        >
          <tbody>
            <tr>
              <td
                ` + htmlAttrs(lit("style", c.sectionStyle("td"))) + `
              >
                <!--[if mso | IE]>
                  <table role="presentation" border="0" cellpadding="0" cellspacing="0">
                <![endif]-->
                  ` + children(c) + `
                <!--[if mso | IE]>
                  </table>
                <![endif]-->
              </td>
            </tr>
          </tbody>
        </table>
        ` + innerEnd + `
      </div>
    `
}

func renderSection(c *comp) string { return renderSectionLike(c, renderSectionChildren) }

func renderSectionLike(c *comp, children func(*comp) string) string {
	if c.fullWidth() {
		inner := `
        ` + renderSectionBefore(c) + `
        ` + renderSectionBody(c, children) + `
        ` + sectionAfter + `
      `
		if c.hasBackground() {
			inner = renderSectionWithBackground(c, inner)
		}
		return `
      <table
        ` + htmlAttrs(
			lit("align", "center"),
			c.pa("class", "css-class"),
			c.pa("background", "background-url"),
			lit("border", "0"),
			lit("cellpadding", "0"),
			lit("cellspacing", "0"),
			lit("role", "presentation"),
			lit("style", c.sectionStyle("tableFullwidth")),
		) + `
      >
        <tbody>
          <tr>
            <td>
              ` + inner + `
            </td>
          </tr>
        </tbody>
      </table>
    `
	}
	section := renderSectionBody(c, children)
	if c.hasBackground() {
		section = renderSectionWithBackground(c, section)
	}
	return `
      ` + renderSectionBefore(c) + `
      ` + section + `
      ` + sectionAfter + `
    `
}
