package render

// kind describes one component: the attributes it takes with their MJML
// types, its defaults, the children it may hold and how it renders. The
// tables follow each MJML 4.15.3 component's allowedAttributes,
// defaultAttributes and the preset's dependencies.
type kind struct {
	allowed  map[string]string
	defaults map[string]string
	children []string
	// raw components (mj-raw and comments) are not wrapped in table cells by
	// their parents and do not count as siblings when columns share a width.
	raw    bool
	render func(c *comp) string
	// childWidth is the width given to children; nil keeps the parent's.
	childWidth func(c *comp) string
	// tdOutlook is the style of the Outlook cell a section wraps around a
	// column or a group.
	tdOutlook func(c *comp) string
	// widthAsPixel is a column's or group's width in pixels.
	widthAsPixel func(c *comp) string
}

var kinds map[string]*kind

// unsupported are MJML components mjml-mini does not compile.
var unsupported = map[string]bool{
	"mj-accordion": true, "mj-accordion-element": true, "mj-accordion-text": true, "mj-accordion-title": true,
	"mj-carousel": true, "mj-carousel-image": true, "mj-hero": true, "mj-html-attribute": true,
	"mj-html-attributes": true, "mj-include": true, "mj-navbar": true, "mj-navbar-link": true, "mj-selector": true,
}

// headTags are the elements mj-head may hold, with the attributes each takes.
var headTags = map[string]map[string]string{
	"mj-attributes": {},
	"mj-breakpoint": {"width": "unit(px)"},
	"mj-font":       {"name": "string", "href": "string"},
	"mj-preview":    {},
	"mj-raw":        {"position": "enum(file-start)"},
	"mj-style":      {"inline": "string"},
	"mj-title":      {},
}

var paddings = map[string]string{
	"padding":        "unit(px,%){1,4}",
	"padding-top":    "unit(px,%)",
	"padding-bottom": "unit(px,%)",
	"padding-left":   "unit(px,%)",
	"padding-right":  "unit(px,%)",
}

func with(m map[string]string, more ...map[string]string) map[string]string {
	out := map[string]string{}
	for k, v := range m {
		out[k] = v
	}
	for _, mm := range more {
		for k, v := range mm {
			out[k] = v
		}
	}
	return out
}

var sectionAttrs = with(map[string]string{
	"background-color":      "color",
	"background-url":        "string",
	"background-repeat":     "enum(repeat,no-repeat)",
	"background-size":       "string",
	"background-position":   "string",
	"background-position-x": "string",
	"background-position-y": "string",
	"border":                "string",
	"border-bottom":         "string",
	"border-left":           "string",
	"border-radius":         "string",
	"border-right":          "string",
	"border-top":            "string",
	"direction":             "enum(ltr,rtl)",
	"full-width":            "enum(full-width,false,)",
	"text-align":            "enum(left,center,right)",
	"text-padding":          "unit(px,%){1,4}",
}, paddings)

var sectionDefaults = map[string]string{
	"background-repeat":   "repeat",
	"background-size":     "auto",
	"background-position": "top center",
	"direction":           "ltr",
	"padding":             "20px 0",
	"text-align":          "center",
	"text-padding":        "4px 4px 4px 0",
}

func init() {
	columnChildren := []string{"mj-button", "mj-divider", "mj-image", "mj-raw", "mj-social", "mj-spacer", "mj-table", "mj-text"}
	kinds = map[string]*kind{
		"mj-body": {
			allowed:    map[string]string{"width": "unit(px)", "background-color": "color"},
			defaults:   map[string]string{"width": "600px"},
			children:   []string{"mj-raw", "mj-section", "mj-wrapper"},
			render:     renderBody,
			childWidth: func(c *comp) string { return c.attr("width") },
		},
		"mj-section": {
			allowed:    sectionAttrs,
			defaults:   sectionDefaults,
			children:   []string{"mj-column", "mj-group", "mj-raw"},
			render:     renderSection,
			childWidth: sectionChildWidth,
		},
		"mj-column": {
			allowed: with(map[string]string{
				"background-color":       "color",
				"border":                 "string",
				"border-bottom":          "string",
				"border-left":            "string",
				"border-radius":          "unit(px,%){1,4}",
				"border-right":           "string",
				"border-top":             "string",
				"direction":              "enum(ltr,rtl)",
				"inner-background-color": "color",
				"inner-border":           "string",
				"inner-border-bottom":    "string",
				"inner-border-left":      "string",
				"inner-border-radius":    "unit(px,%){1,4}",
				"inner-border-right":     "string",
				"inner-border-top":       "string",
				"vertical-align":         "enum(top,bottom,middle)",
				"width":                  "unit(px,%)",
			}, paddings),
			defaults:     map[string]string{"direction": "ltr", "vertical-align": "top"},
			children:     columnChildren,
			render:       renderColumn,
			childWidth:   columnChildWidth,
			tdOutlook:    columnTdOutlook,
			widthAsPixel: columnWidthAsPixel,
		},
		"mj-text": {
			allowed: with(map[string]string{
				"align":                      "enum(left,right,center,justify)",
				"background-color":           "color",
				"color":                      "color",
				"container-background-color": "color",
				"font-family":                "string",
				"font-size":                  "unit(px)",
				"font-style":                 "string",
				"font-weight":                "string",
				"height":                     "unit(px,%)",
				"letter-spacing":             "unitWithNegative(px,em)",
				"line-height":                "unit(px,%,)",
				"text-decoration":            "string",
				"text-transform":             "string",
				"vertical-align":             "enum(top,bottom,middle)",
			}, paddings),
			defaults: map[string]string{
				"align":       "left",
				"color":       "#000000",
				"font-family": "Ubuntu, Helvetica, Arial, sans-serif",
				"font-size":   "13px",
				"line-height": "1",
				"padding":     "10px 25px",
			},
			render: renderText,
		},
		"mj-button": {
			allowed: with(map[string]string{
				"align":                      "enum(left,center,right)",
				"background-color":           "color",
				"border-bottom":              "string",
				"border-left":                "string",
				"border-radius":              "string",
				"border-right":               "string",
				"border-top":                 "string",
				"border":                     "string",
				"color":                      "color",
				"container-background-color": "color",
				"font-family":                "string",
				"font-size":                  "unit(px)",
				"font-style":                 "string",
				"font-weight":                "string",
				"height":                     "unit(px,%)",
				"href":                       "string",
				"name":                       "string",
				"title":                      "string",
				"inner-padding":              "unit(px,%){1,4}",
				"letter-spacing":             "unitWithNegative(px,em)",
				"line-height":                "unit(px,%,)",
				"rel":                        "string",
				"target":                     "string",
				"text-decoration":            "string",
				"text-transform":             "string",
				"vertical-align":             "enum(top,bottom,middle)",
				"text-align":                 "enum(left,right,center)",
				"width":                      "unit(px,%)",
			}, paddings),
			defaults: map[string]string{
				"align":            "center",
				"background-color": "#414141",
				"border":           "none",
				"border-radius":    "3px",
				"color":            "#ffffff",
				"font-family":      "Ubuntu, Helvetica, Arial, sans-serif",
				"font-size":        "13px",
				"font-weight":      "normal",
				"inner-padding":    "10px 25px",
				"line-height":      "120%",
				"padding":          "10px 25px",
				"target":           "_blank",
				"text-decoration":  "none",
				"text-transform":   "none",
				"vertical-align":   "middle",
			},
			render: renderButton,
		},
		"mj-image": {
			allowed: with(map[string]string{
				"alt":                        "string",
				"href":                       "string",
				"name":                       "string",
				"src":                        "string",
				"srcset":                     "string",
				"sizes":                      "string",
				"title":                      "string",
				"rel":                        "string",
				"align":                      "enum(left,center,right)",
				"border":                     "string",
				"border-bottom":              "string",
				"border-left":                "string",
				"border-right":               "string",
				"border-top":                 "string",
				"border-radius":              "unit(px,%){1,4}",
				"container-background-color": "color",
				"fluid-on-mobile":            "boolean",
				"target":                     "string",
				"width":                      "unit(px)",
				"height":                     "unit(px,auto)",
				"max-height":                 "unit(px,%)",
				"font-size":                  "unit(px)",
				"usemap":                     "string",
			}, paddings),
			defaults: map[string]string{
				"alt":       "",
				"align":     "center",
				"border":    "0",
				"height":    "auto",
				"padding":   "10px 25px",
				"target":    "_blank",
				"font-size": "13px",
			},
			render: renderImage,
		},
		"mj-divider": {
			allowed: with(map[string]string{
				"border-color":               "color",
				"border-style":               "string",
				"border-width":               "unit(px)",
				"container-background-color": "color",
				"width":                      "unit(px,%)",
				"align":                      "enum(left,center,right)",
			}, paddings),
			defaults: map[string]string{
				"border-color": "#000000",
				"border-style": "solid",
				"border-width": "4px",
				"padding":      "10px 25px",
				"width":        "100%",
				"align":        "center",
			},
			render: renderDivider,
		},
		"mj-spacer": {
			allowed: with(map[string]string{
				"border":                     "string",
				"border-bottom":              "string",
				"border-left":                "string",
				"border-right":               "string",
				"border-top":                 "string",
				"container-background-color": "color",
				"height":                     "unit(px,%)",
			}, paddings),
			defaults: map[string]string{"height": "20px"},
			render:   renderSpacer,
		},
		"mj-wrapper": {
			allowed:    sectionAttrs,
			defaults:   sectionDefaults,
			children:   []string{"mj-raw", "mj-section"},
			render:     renderWrapper,
			childWidth: sectionChildWidth,
		},
		"mj-group": {
			allowed: map[string]string{
				"background-color": "color",
				"direction":        "enum(ltr,rtl)",
				"vertical-align":   "enum(top,bottom,middle)",
				"width":            "unit(px,%)",
			},
			defaults:     map[string]string{"direction": "ltr"},
			children:     []string{"mj-column", "mj-raw"},
			render:       renderGroup,
			childWidth:   groupChildWidth,
			tdOutlook:    groupTdOutlook,
			widthAsPixel: groupWidthAsPixel,
		},
		"mj-table": {
			allowed: with(map[string]string{
				"align":                      "enum(left,right,center)",
				"border":                     "string",
				"cellpadding":                "integer",
				"cellspacing":                "integer",
				"container-background-color": "color",
				"color":                      "color",
				"font-family":                "string",
				"font-size":                  "unit(px)",
				"font-weight":                "string",
				"line-height":                "unit(px,%,)",
				"role":                       "enum(none,presentation)",
				"table-layout":               "enum(auto,fixed,initial,inherit)",
				"vertical-align":             "enum(top,bottom,middle)",
				"width":                      "unit(px,%)",
			}, paddings),
			defaults: map[string]string{
				"align":        "left",
				"border":       "none",
				"cellpadding":  "0",
				"cellspacing":  "0",
				"color":        "#000000",
				"font-family":  "Ubuntu, Helvetica, Arial, sans-serif",
				"font-size":    "13px",
				"line-height":  "22px",
				"padding":      "10px 25px",
				"table-layout": "auto",
				"width":        "100%",
			},
			render: renderTable,
		},
		"mj-social": {
			allowed: with(map[string]string{
				"align":                      "enum(left,right,center)",
				"border-radius":              "unit(px,%)",
				"container-background-color": "color",
				"color":                      "color",
				"font-family":                "string",
				"font-size":                  "unit(px)",
				"font-style":                 "string",
				"font-weight":                "string",
				"icon-size":                  "unit(px,%)",
				"icon-height":                "unit(px,%)",
				"icon-padding":               "unit(px,%){1,4}",
				"inner-padding":              "unit(px,%){1,4}",
				"line-height":                "unit(px,%,)",
				"mode":                       "enum(horizontal,vertical)",
				"table-layout":               "enum(auto,fixed)",
				"text-padding":               "unit(px,%){1,4}",
				"text-decoration":            "string",
				"vertical-align":             "enum(top,bottom,middle)",
			}, paddings),
			defaults: map[string]string{
				"align":           "center",
				"border-radius":   "3px",
				"color":           "#333333",
				"font-family":     "Ubuntu, Helvetica, Arial, sans-serif",
				"font-size":       "13px",
				"icon-size":       "20px",
				"line-height":     "22px",
				"mode":            "horizontal",
				"padding":         "10px 25px",
				"text-decoration": "none",
			},
			children: []string{"mj-raw", "mj-social-element"},
			render:   renderSocial,
		},
		"mj-social-element": {
			allowed: with(map[string]string{
				"align":            "enum(left,center,right)",
				"background-color": "color",
				"color":            "color",
				"border-radius":    "unit(px)",
				"font-family":      "string",
				"font-size":        "unit(px)",
				"font-style":       "string",
				"font-weight":      "string",
				"href":             "string",
				"icon-size":        "unit(px,%)",
				"icon-height":      "unit(px,%)",
				"icon-padding":     "unit(px,%){1,4}",
				"line-height":      "unit(px,%,)",
				"name":             "string",
				"text-padding":     "unit(px,%){1,4}",
				"rel":              "string",
				"src":              "string",
				"srcset":           "string",
				"sizes":            "string",
				"alt":              "string",
				"title":            "string",
				"target":           "string",
				"text-decoration":  "string",
				"vertical-align":   "enum(top,middle,bottom)",
			}, paddings),
			defaults: map[string]string{
				"alt":             "",
				"align":           "left",
				"color":           "#000",
				"border-radius":   "3px",
				"font-family":     "Ubuntu, Helvetica, Arial, sans-serif",
				"font-size":       "13px",
				"line-height":     "1",
				"padding":         "4px",
				"text-padding":    "4px 4px 4px 0",
				"target":          "_blank",
				"text-decoration": "none",
				"vertical-align":  "middle",
			},
			render: renderSocialElement,
		},
		"mj-raw": {
			allowed: map[string]string{"position": "enum(file-start)"},
			raw:     true,
			render:  func(c *comp) string { return c.n.content },
		},
	}
}
