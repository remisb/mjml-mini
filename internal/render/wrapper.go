package render

// mj-wrapper: mjml-wrapper/lib/index.js, an mj-section whose children are
// sections, each in an Outlook row of the wrapper's width.

func renderWrapper(c *comp) string { return renderSectionLike(c, renderWrapperChildren) }

func renderWrapperChildren(c *comp) string {
	return `
      ` + c.renderChildren(nil, false, func(ch *comp) string {
		if ch.k.raw {
			return ch.render()
		}
		return `
          <!--[if mso | IE]>
            <tr>
              <td
                ` + htmlAttrs(
			ch.p("align"),
			lit("class", suffixClasses(ch.attr("css-class"), "outlook")),
			lit("width", c.width),
		) + `
              >
          <![endif]-->
            ` + ch.render() + `
          <!--[if mso | IE]>
              </td>
            </tr>
          <![endif]-->
        `
	}) + `
    `
}
