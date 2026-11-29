package render

import (
	"strings"

	"github.com/remisb/mjml-mini/internal/css"
)

// mj-divider: mjml-divider/lib/index.js.

func (c *comp) dividerStyle(width string) string {
	margin := "0px auto"
	switch c.attr("align") {
	case "left":
		margin = "0px"
	case "right":
		margin = "0px 0px 0px auto"
	}
	border := strings.Join([]string{c.attr("border-style"), c.attr("border-width"), c.attr("border-color")}, " ")
	return styles(lit("border-top", border), lit("font-size", "1px"), lit("margin", margin), maybe("width", width, width != "" || c.has("width")))
}

func (c *comp) dividerOutlookWidth() string {
	padding := c.shorthand("padding", "left") + c.shorthand("padding", "right")
	width := c.attr("width")
	w, unit := css.Width(width, false)
	switch unit {
	case "%":
		effective := parseInt(c.width) - padding
		return num(effective*(parseInt(num(w))/100)) + "px"
	case "px":
		return width
	}
	return num(parseInt(c.width)-padding) + "px"
}

func renderDivider(c *comp) string {
	outlook := c.dividerOutlookWidth()
	return `
      <p
        ` + htmlAttrs(lit("style", c.dividerStyle(c.attr("width")))) + `
      >
      </p>
      ` + `
      <!--[if mso | IE]>
        <table
          ` + htmlAttrs(
		c.p("align"), lit("border", "0"), lit("cellpadding", "0"), lit("cellspacing", "0"),
		lit("style", c.dividerStyle(outlook)), lit("role", "presentation"), lit("width", outlook),
	) + `
        >
          <tr>
            <td style="height:0;line-height:0;">
              &nbsp;
            </td>
          </tr>
        </table>
      <![endif]-->
    ` + `
    `
}
