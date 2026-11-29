package render

import "strings"

// mj-social and mj-social-element: mjml-social/lib/Social.js and
// SocialElement.js.

const socialIcons = "https://www.mailjet.com/images/theme/v1/icons/ico-social/"

type network struct{ shareURL, background, src string }

var networks = map[string]network{
	"facebook":   {"https://www.facebook.com/sharer/sharer.php?u=[[URL]]", "#3b5998", socialIcons + "facebook.png"},
	"twitter":    {"https://twitter.com/intent/tweet?url=[[URL]]", "#55acee", socialIcons + "twitter.png"},
	"x":          {"https://twitter.com/intent/tweet?url=[[URL]]", "#000000", socialIcons + "twitter-x.png"},
	"google":     {"https://plus.google.com/share?url=[[URL]]", "#dc4e41", socialIcons + "google-plus.png"},
	"pinterest":  {"https://pinterest.com/pin/create/button/?url=[[URL]]&media=&description=", "#bd081c", socialIcons + "pinterest.png"},
	"linkedin":   {"https://www.linkedin.com/shareArticle?mini=true&url=[[URL]]&title=&summary=&source=", "#0077b5", socialIcons + "linkedin.png"},
	"instagram":  {"", "#3f729b", socialIcons + "instagram.png"},
	"web":        {"", "#4BADE9", socialIcons + "web.png"},
	"snapchat":   {"", "#FFFA54", socialIcons + "snapchat.png"},
	"youtube":    {"", "#EB3323", socialIcons + "youtube.png"},
	"tumblr":     {"https://www.tumblr.com/widgets/share/tool?canonicalUrl=[[URL]]", "#344356", socialIcons + "tumblr.png"},
	"github":     {"", "#000000", socialIcons + "github.png"},
	"xing":       {"https://www.xing.com/app/user?op=share&url=[[URL]]", "#296366", socialIcons + "xing.png"},
	"vimeo":      {"", "#53B4E7", socialIcons + "vimeo.png"},
	"medium":     {"", "#000000", socialIcons + "medium.png"},
	"soundcloud": {"", "#EF7F31", socialIcons + "soundcloud.png"},
	"dribbble":   {"", "#D95988", socialIcons + "dribbble.png"},
}

func init() {
	// Every network also comes as <name>-noshare, linking href as it is.
	for name, n := range networks {
		if !strings.HasSuffix(name, "-noshare") {
			n.shareURL = "[[URL]]"
			networks[name+"-noshare"] = n
		}
	}
}

// socialAttrs are what mj-social passes to its elements.
func (c *comp) socialAttrs() map[string]string {
	out := map[string]string{}
	if v := c.attr("inner-padding"); v != "" {
		out["padding"] = v
	}
	for _, a := range []string{"border-radius", "color", "font-family", "font-size", "font-weight", "font-style", "icon-size", "icon-height", "icon-padding", "text-padding", "line-height", "text-decoration"} {
		if v, ok := c.get(a); ok {
			out[a] = v
		}
	}
	return out
}

func renderSocial(c *comp) string {
	if c.attr("mode") == "horizontal" {
		return `
      ` + renderSocialHorizontal(c) + `
    `
	}
	return `
      ` + `
      <table
        ` + htmlAttrs(
		lit("border", "0"), lit("cellpadding", "0"), lit("cellspacing", "0"), lit("role", "presentation"),
		lit("style", styles(lit("margin", "0px"))),
	) + `
      >
        <tbody>
          ` + c.renderChildren(c.socialAttrs(), false, nil) + `
        </tbody>
      </table>
    ` + `
    `
}

func renderSocialHorizontal(c *comp) string {
	return `
     <!--[if mso | IE]>
      <table
        ` + htmlAttrs(c.p("align"), lit("border", "0"), lit("cellpadding", "0"), lit("cellspacing", "0"), lit("role", "presentation")) + `
      >
        <tr>
      <![endif]-->
      ` + c.renderChildren(c.socialAttrs(), false, func(ch *comp) string {
		if ch.k.raw {
			return ch.render()
		}
		return `
            <!--[if mso | IE]>
              <td>
            <![endif]-->
              <table
                ` + htmlAttrs(
			c.p("align"), lit("border", "0"), lit("cellpadding", "0"), lit("cellspacing", "0"), lit("role", "presentation"),
			lit("style", styles(lit("float", "none"), lit("display", "inline-table"))),
		) + `
              >
                <tbody>
                  ` + ch.render() + `
                </tbody>
              </table>
            <!--[if mso | IE]>
              </td>
            <![endif]-->
          `
	}) + `
      <!--[if mso | IE]>
          </tr>
        </table>
      <![endif]-->
    `
}

// socialLook is SocialElement's getSocialAttributes: its own attributes,
// else the named network's.
type socialLook struct {
	href                                     string
	hrefSet                                  bool
	iconSize, iconHeight, srcset, sizes, src av
	background                               av
}

func (c *comp) socialLook() socialLook {
	n := networks[c.attr("name")]
	look := socialLook{}
	look.href, look.hrefSet = c.get("href")
	if look.href != "" && n.shareURL != "" {
		look.href = strings.Replace(n.shareURL, "[[URL]]", look.href, 1)
	}
	or := func(name, fallback string) av {
		if v := c.attr(name); v != "" {
			return lit(name, v)
		}
		return maybe(name, fallback, fallback != "")
	}
	look.iconSize = or("icon-size", "")
	look.iconHeight = or("icon-height", "")
	look.srcset = or("srcset", "")
	look.sizes = or("sizes", "")
	look.src = or("src", n.src)
	look.background = or("background-color", n.background)
	return look
}

func renderSocialElement(c *comp) string {
	look := c.socialLook()
	iconHeight := look.iconHeight
	if !iconHeight.set {
		iconHeight = look.iconSize
	}
	hasLink := c.is("href")
	href := maybe("href", look.href, look.hrefSet)
	openLink, closeLink := "", ""
	if hasLink {
		openLink = `<a ` + htmlAttrs(href, c.p("rel"), c.p("target")) + `>`
		closeLink = "</a>"
	}
	text := ""
	if content := c.n.content; content != "" {
		textStyle := lit("style", styles(
			c.p("color"), c.p("font-size"), c.p("font-weight"), c.p("font-style"),
			c.p("font-family"), c.p("line-height"), c.p("text-decoration"),
		))
		open, end := `<span
                    `+htmlAttrs(textStyle)+`>`, "</span>"
		if hasLink {
			open = `<a
                ` + htmlAttrs(href, textStyle, c.p("rel"), c.p("target")) + `>`
			end = "</a>"
		}
		text = `
          <td ` + htmlAttrs(lit("style", styles(lit("vertical-align", "middle"), c.pa("padding", "text-padding")))) + `>
            ` + open + `
              ` + content + `
            ` + end + `
          </td>
          `
	}
	return `
      <tr
        ` + htmlAttrs(c.pa("class", "css-class")) + `
      >
        <td ` + htmlAttrs(lit("style", styles(
		c.p("padding"), c.p("padding-top"), c.p("padding-right"), c.p("padding-bottom"), c.p("padding-left"),
		c.p("vertical-align"),
	))) + `>
          <table
            ` + htmlAttrs(
		lit("border", "0"), lit("cellpadding", "0"), lit("cellspacing", "0"), lit("role", "presentation"),
		lit("style", styles(
			av{"background", look.background.value, look.background.set},
			c.p("border-radius"),
			av{"width", look.iconSize.value, look.iconSize.set},
		)),
	) + `
          >
            <tbody>
              <tr>
                <td ` + htmlAttrs(lit("style", styles(
		c.pa("padding", "icon-padding"), lit("font-size", "0"),
		av{"height", iconHeight.value, iconHeight.set}, lit("vertical-align", "middle"),
		av{"width", look.iconSize.value, look.iconSize.set},
	))) + `>
                  ` + openLink + `
                    <img
                      ` + htmlAttrs(
		c.p("alt"), c.p("title"),
		lit("height", num(parseInt(iconHeight.value))),
		av{"src", look.src.value, look.src.set},
		lit("style", styles(c.p("border-radius"), lit("display", "block"))),
		lit("width", num(parseInt(look.iconSize.value))),
		av{"sizes", look.sizes.value, look.sizes.set},
		av{"srcset", look.srcset.value, look.srcset.set},
	) + `
                    />
                  ` + closeLink + `
                </td>
              </tr>
            </tbody>
          </table>
        </td>
        ` + text + `
      </tr>
    `
}
