package render

import (
	"math"

	"github.com/remisb/mjml-mini/internal/css"
)

// mj-image: mjml-image/lib/index.js.

func imageHeadStyle(breakpoint string) string {
	return `
    @media only screen and (max-width:` + css.LowerBreakpoint(breakpoint) + `) {
      table.mj-full-width-mobile { width: 100% !important; }
      td.mj-full-width-mobile { width: auto !important; }
    }
  `
}

// imageWidth is the image's width: its own, at most the room it has.
func (c *comp) imageWidth() float64 {
	width := math.Inf(1)
	if v := c.attr("width"); v != "" {
		width = parseInt(v)
	}
	_, _, _, box := c.boxWidths()
	// lodash's min skips NaN.
	if math.IsNaN(width) || box < width {
		return box
	}
	return width
}

func renderImage(c *comp) string {
	c.d.addHeadStyle("mj-image", imageHeadStyle)
	w := c.imageWidth()
	full := c.attr("full-width") == "full-width"
	pw, unit := css.Width(num(w), false)
	width := num(pw) + unit

	height := unset("height")
	if h := c.attr("height"); h != "" {
		if h == "auto" {
			height = lit("height", h)
		} else {
			height = lit("height", num(parseInt(h)))
		}
	}
	img := `
      <img
        ` + htmlAttrs(
		c.p("alt"), c.p("src"), c.p("srcset"), c.p("sizes"),
		lit("style", styles(
			c.p("border"), c.p("border-left"), c.p("border-right"), c.p("border-top"), c.p("border-bottom"),
			c.p("border-radius"), lit("display", "block"), lit("outline", "none"), lit("text-decoration", "none"),
			c.p("height"), c.p("max-height"), maybe("min-width", "100%", full), lit("width", "100%"),
			maybe("max-width", "100%", full), c.p("font-size"),
		)),
		c.p("title"), lit("width", num(w)), c.p("usemap"), height,
	) + `
      />
    `
	if c.is("href") {
		img = `
        <a
          ` + htmlAttrs(c.p("href"), c.p("target"), c.p("rel"), c.p("name"), c.p("title")) + `
        >
          ` + img + `
        </a>
      `
	}
	fluid := maybe("class", "mj-full-width-mobile", c.is("fluid-on-mobile"))
	return `
      <table
        ` + htmlAttrs(
		lit("border", "0"), lit("cellpadding", "0"), lit("cellspacing", "0"), lit("role", "presentation"),
		lit("style", styles(
			maybe("min-width", "100%", full), maybe("max-width", "100%", full), maybe("width", width, full),
			lit("border-collapse", "collapse"), lit("border-spacing", "0px"),
		)),
		fluid,
	) + `
      >
        <tbody>
          <tr>
            <td ` + htmlAttrs(lit("style", styles(maybe("width", width, !full))), fluid) + `>
              ` + img + `
            </td>
          </tr>
        </tbody>
      </table>
    `
}
