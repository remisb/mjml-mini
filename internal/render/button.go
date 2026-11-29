package render

import (
	"github.com/remisb/mjml-mini/internal/css"
	"github.com/remisb/mjml-mini/internal/plain"
)

// mj-button: mjml-button/lib/index.js.

// buttonLinkWidth is the link's width: the button's, less its inner padding
// and borders. Percentages are left to the table.
func (c *comp) buttonLinkWidth() av {
	width := c.attr("width")
	if width == "" {
		return unset("width")
	}
	w, unit := css.Width(width, false)
	if unit != "px" {
		return unset("width")
	}
	_, borders, _, _ := c.boxWidths()
	inner := c.shorthand("inner-padding", "left") + c.shorthand("inner-padding", "right")
	return lit("width", num(w-inner-borders)+"px")
}

func renderButton(c *comp) string {
	tag := "p"
	href := ""
	if c.is("href") {
		tag = "a"
		href = c.attr("href")
	}
	c.d.addText(plain.Link(c.n.content, href))
	target := unset("target")
	if tag == "a" {
		target = c.p("target")
	}
	bg := c.attr("background-color")
	return `
      <table
        ` + htmlAttrs(
		lit("border", "0"), lit("cellpadding", "0"), lit("cellspacing", "0"), lit("role", "presentation"),
		lit("style", styles(lit("border-collapse", "separate"), c.p("width"), lit("line-height", "100%"))),
	) + `
      >
        <tbody>
          <tr>
            <td
              ` + htmlAttrs(
		lit("align", "center"),
		maybe("bgcolor", bg, bg != "none" && c.has("background-color")),
		lit("role", "presentation"),
		lit("style", styles(
			c.p("border"), c.p("border-bottom"), c.p("border-left"), c.p("border-radius"),
			c.p("border-right"), c.p("border-top"), lit("cursor", "auto"), c.p("font-style"),
			c.p("height"), c.pa("mso-padding-alt", "inner-padding"), c.p("text-align"),
			c.pa("background", "background-color"),
		)),
		c.pa("valign", "vertical-align"),
	) + `
            >
              <` + tag + `
                ` + htmlAttrs(
		c.p("href"), c.p("name"), c.p("rel"), c.p("title"),
		lit("style", styles(
			lit("display", "inline-block"),
			c.buttonLinkWidth(),
			c.pa("background", "background-color"),
			c.p("color"), c.p("font-family"), c.p("font-size"), c.p("font-style"), c.p("font-weight"),
			c.p("line-height"), c.p("letter-spacing"), lit("margin", "0"),
			c.p("text-decoration"), c.p("text-transform"),
			c.pa("padding", "inner-padding"), lit("mso-padding-alt", "0px"), c.p("border-radius"),
		)),
		target,
	) + `
              >
                ` + c.n.content + `
              </` + tag + `>
            </td>
          </tr>
        </tbody>
      </table>
    `
}
