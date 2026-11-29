package render

import (
	"strings"

	"github.com/remisb/mjml-mini/internal/css"
)

// mj-column: mjml-column/lib/index.js.

func columnChildWidth(c *comp) string {
	_, borders, paddings, _ := c.boxWidths()
	innerBorders := c.border("left", "inner-border") + c.border("right", "inner-border")
	all := paddings + borders + innerBorders
	width := c.attr("width")
	if width == "" {
		width = num(parseFloat(c.width)/float64(c.nonRaw)) + "px"
	}
	w, unit := css.Width(width, true)
	if unit == "%" {
		return num(parseFloat(c.width)*w/100-all) + "px"
	}
	return num(w-all) + "px"
}

func (c *comp) hasGutter() bool {
	for _, a := range []string{"padding", "padding-bottom", "padding-left", "padding-right", "padding-top"} {
		if _, ok := c.get(a); ok {
			return true
		}
	}
	return false
}

func (c *comp) columnTableStyle() []av {
	return []av{
		c.p("background-color"), c.p("border"), c.p("border-bottom"), c.p("border-left"),
		c.p("border-radius"), c.p("border-right"), c.p("border-top"), c.p("vertical-align"),
	}
}

func (c *comp) columnMobileWidth() string {
	if !c.mobileWidth {
		return "100%"
	}
	width, ok := c.get("width")
	if !ok {
		return num(parseInt(num(100/float64(c.nonRaw)))) + "%"
	}
	w, unit := css.Width(width, true)
	if unit == "%" {
		return width
	}
	return num(w/parseInt(c.width)*100) + "%"
}

// columnParsedWidth is the column's width, or its share of the section.
func (c *comp) columnParsedWidth() (float64, string) {
	width := c.attr("width")
	if width == "" {
		width = num(100/float64(c.nonRaw)) + "%"
	}
	return css.Width(width, true)
}

func columnWidthAsPixel(c *comp) string {
	w, unit := c.columnParsedWidth()
	w, unit = css.Width(num(w)+unit, true)
	if unit == "%" {
		return num(parseFloat(c.width)*w/100) + "px"
	}
	return num(w) + "px"
}

func columnTdOutlook(c *comp) string {
	return styles(c.p("vertical-align"), lit("width", columnWidthAsPixel(c)))
}

func (c *comp) columnClass() string {
	w, unit := c.columnParsedWidth()
	nb := strings.Replace(num(w), ".", "-", 1)
	class := "mj-column-px-" + nb
	if unit == "%" {
		class = "mj-column-per-" + nb
	}
	c.d.addMediaQuery(class, w, unit)
	return class
}

func renderColumnGutter(c *comp) string {
	gutter := append(c.columnTableStyle(), c.p("padding"), c.p("padding-top"), c.p("padding-right"), c.p("padding-bottom"), c.p("padding-left"))
	return `
      <table
        ` + htmlAttrs(lit("border", "0"), lit("cellpadding", "0"), lit("cellspacing", "0"), lit("role", "presentation"), lit("width", "100%")) + `
      >
        <tbody>
          <tr>
            <td ` + htmlAttrs(lit("style", styles(gutter...))) + `>
              ` + renderColumnTable(c) + `
            </td>
          </tr>
        </tbody>
      </table>
    `
}

func renderColumnTable(c *comp) string {
	table := c.columnTableStyle()
	if c.hasGutter() {
		table = []av{
			c.pa("background-color", "inner-background-color"),
			c.pa("border", "inner-border"),
			c.pa("border-bottom", "inner-border-bottom"),
			c.pa("border-left", "inner-border-left"),
			c.pa("border-radius", "inner-border-radius"),
			c.pa("border-right", "inner-border-right"),
			c.pa("border-top", "inner-border-top"),
		}
	}
	return `
      <table
        ` + htmlAttrs(
		lit("border", "0"), lit("cellpadding", "0"), lit("cellspacing", "0"), lit("role", "presentation"),
		lit("style", styles(table...)), lit("width", "100%"),
	) + `
      >
        <tbody>
          ` + c.renderChildren(nil, false, renderColumnChild) + `
        </tbody>
      </table>
    `
}

// renderColumnChild puts a content component in its row and cell.
func renderColumnChild(ch *comp) string {
	if ch.k.raw {
		return ch.render()
	}
	return `
              <tr>
                <td
                  ` + htmlAttrs(
		ch.p("align"),
		ch.pa("class", "css-class"),
		lit("style", styles(
			ch.pa("background", "container-background-color"),
			lit("font-size", "0px"),
			ch.p("padding"), ch.p("padding-top"), ch.p("padding-right"), ch.p("padding-bottom"), ch.p("padding-left"),
			lit("word-break", "break-word"),
		)),
	) + `
                >
                  ` + ch.render() + `
                </td>
              </tr>
            `
}

func renderColumn(c *comp) string {
	class := c.columnClass() + " mj-outlook-group-fix"
	if v := c.attr("css-class"); v != "" {
		class += " " + v
	}
	// Render the children once: rendering adds media queries and text.
	var inner string
	if c.hasGutter() {
		inner = renderColumnGutter(c)
	} else {
		inner = renderColumnTable(c)
	}
	return `
      <div
        ` + htmlAttrs(
		lit("class", class),
		lit("style", styles(
			lit("font-size", "0px"),
			lit("text-align", "left"),
			c.p("direction"),
			lit("display", "inline-block"),
			c.p("vertical-align"),
			lit("width", c.columnMobileWidth()),
		)),
	) + `
      >
        ` + inner + `
      </div>
    `
}
