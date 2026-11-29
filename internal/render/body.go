package render

// mj-body: mjml-body/lib/index.js.
func renderBody(c *comp) string {
	c.d.backgroundColor = c.attr("background-color")
	return `
      <div
        ` + htmlAttrs(
		c.pa("class", "css-class"),
		lit("style", styles(c.p("background-color"))),
		lit("lang", c.d.lang),
		lit("dir", c.d.dir),
	) + `
      >
        ` + c.renderChildren(nil, false, nil) + `
      </div>
    `
}
