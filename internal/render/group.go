package render

import (
	"github.com/remisb/mjml-mini/internal/css"
)

// mj-group: mjml-group/lib/index.js. Its columns keep their widths on
// phones: they get MJML's mobileWidth.

func groupChildWidth(c *comp) string {
	padding := c.shorthand("padding", "left") + c.shorthand("padding", "right")
	width := c.attr("width")
	if width == "" {
		width = num(parseFloat(c.width)/float64(c.nonRaw)) + "px"
	}
	w, unit := css.Width(width, true)
	if unit == "%" {
		return num(parseFloat(c.width)*w/100-padding) + "px"
	}
	return num(w-padding) + "px"
}

func (c *comp) groupParsedWidth() (float64, string) {
	width := c.attr("width")
	if width == "" {
		width = num(100/float64(c.nonRaw)) + "%"
	}
	return css.Width(width, true)
}

func groupWidthAsPixel(c *comp) string {
	w, unit := c.groupParsedWidth()
	w, unit = css.Width(num(w)+unit, true)
	if unit == "%" {
		return num(parseFloat(c.width)*w/100) + "px"
	}
	return num(w) + "px"
}

func groupTdOutlook(c *comp) string {
	return styles(c.p("vertical-align"), lit("width", groupWidthAsPixel(c)))
}

func renderGroup(c *comp) string {
	w, unit := c.groupParsedWidth()
	class := "mj-column-px-" + num(parseInt(num(w)))
	if unit == "%" {
		class = "mj-column-per-" + num(parseInt(num(w)))
	}
	c.d.addMediaQuery(class, w, unit)
	class += " mj-outlook-group-fix"
	if v := c.attr("css-class"); v != "" {
		class += " " + v
	}
	// The width of a column's Outlook cell. MJML divides a percentage by the
	// group's width as a string ("550px"), which prints NaN; columns always
	// pass pixels, so it never shows.
	elementWidth := func(width string) string {
		if width == "" {
			return num(parseInt(c.width)/float64(c.nonRaw)) + "px"
		}
		pw, unit := css.Width(width, true)
		if unit == "%" {
			return "NaNpx"
		}
		return num(pw) + unit
	}
	bg := c.attr("background-color")
	return `
      <div
        ` + htmlAttrs(
		lit("class", class),
		lit("style", styles(
			lit("font-size", "0"), lit("line-height", "0"), lit("text-align", "left"),
			lit("display", "inline-block"), lit("width", "100%"), c.p("direction"),
			c.p("vertical-align"), c.p("background-color"),
		)),
	) + `
      >
        <!--[if mso | IE]>
        <table
          ` + htmlAttrs(
		maybe("bgcolor", bg, bg != "none" && c.has("background-color")),
		lit("border", "0"), lit("cellpadding", "0"), lit("cellspacing", "0"), lit("role", "presentation"),
	) + `
        >
          <tr>
        <![endif]-->
          ` + c.renderChildren(nil, true, func(ch *comp) string {
		if ch.k.raw {
			return ch.render()
		}
		width := ch.attr("width")
		if ch.k.widthAsPixel != nil {
			width = ch.k.widthAsPixel(ch)
		}
		return `
              <!--[if mso | IE]>
              <td
                ` + htmlAttrs(lit("style", styles(
			ch.p("align"), ch.p("vertical-align"), lit("width", elementWidth(width)),
		))) + `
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
          </table>
        <![endif]-->
      </div>
    `
}
