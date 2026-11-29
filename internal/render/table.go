package render

import (
	"github.com/remisb/mjml-mini/internal/css"
	"github.com/remisb/mjml-mini/internal/plain"
)

// mj-table: mjml-table/lib/index.js.
func renderTable(c *comp) string {
	c.d.addText(plain.Text("<table>" + c.n.content + "</table>"))
	width := c.attr("width")
	w, unit := css.Width(width, false)
	if unit != "%" {
		width = num(w)
	}
	return `
      <table
        ` + htmlAttrs(
		c.p("cellpadding"), c.p("cellspacing"), c.p("role"),
		lit("width", width), lit("border", "0"),
		lit("style", styles(
			c.p("color"), c.p("font-family"), c.p("font-size"), c.p("line-height"),
			c.p("table-layout"), c.p("width"), c.p("border"),
		)),
	) + `
      >
        ` + c.n.content + `
      </table>
    `
}
