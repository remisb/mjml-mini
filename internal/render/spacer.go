package render

// mj-spacer: mjml-spacer/lib/index.js.
func renderSpacer(c *comp) string {
	return `
      <div
        ` + htmlAttrs(lit("style", styles(c.p("height"), c.pa("line-height", "height")))) + `
      >&#8202;</div>
    `
}
