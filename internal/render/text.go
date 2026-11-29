package render

import "github.com/remisb/mjml-mini/internal/plain"

// mj-text: mjml-text/lib/index.js.
func renderText(c *comp) string {
	c.d.addText(plain.Text(c.n.content))
	content := `
      <div
        ` + htmlAttrs(lit("style", styles(
		c.p("font-family"), c.p("font-size"), c.p("font-style"), c.p("font-weight"),
		c.p("letter-spacing"), c.p("line-height"), c.pa("text-align", "align"),
		c.p("text-decoration"), c.p("text-transform"), c.p("color"), c.p("height"),
	))) + `
      >` + c.n.content + `</div>
    `
	height := c.attr("height")
	if height == "" {
		return content
	}
	return `
        ` + conditionalTag(`
          <table role="presentation" border="0" cellpadding="0" cellspacing="0"><tr><td height="`+height+`" style="vertical-align:top;height:`+height+`;">
        `) + `
        ` + content + `
        ` + conditionalTag(`
          </td></tr></table>
        `) + `
      `
}
