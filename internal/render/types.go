package render

import (
	"regexp"
	"strings"
	"sync"
)

// MJML's attribute types, checked as its validator checks them: unit(px,%){1,4},
// enum(a,b), color, boolean, integer and string.

var (
	typeMu    sync.Mutex
	typeCache = map[string]func(string) bool{}
)

// validValue reports whether value is valid for the MJML type typ.
func validValue(typ, value string) bool {
	typeMu.Lock()
	check, ok := typeCache[typ]
	if !ok {
		check = compileType(typ)
		typeCache[typ] = check
	}
	typeMu.Unlock()
	return check(value)
}

var (
	rgbaRe  = regexp.MustCompile(`(?i)rgba\(\d{1,3},\s?\d{1,3},\s?\d{1,3},\s?\d(\.\d{1,3})?\)`)
	rgbRe   = regexp.MustCompile(`(?i)rgb\(\d{1,3},\s?\d{1,3},\s?\d{1,3}\)`)
	hexRe   = regexp.MustCompile(`(?i)^#([0-9a-f]{3}){1,2}$`)
	digitRe = regexp.MustCompile(`\d+`)
)

func compileType(typ string) func(string) bool {
	args := ""
	if i, j := strings.IndexByte(typ, '('), strings.IndexByte(typ, ')'); i >= 0 && j > i {
		args = typ[i+1 : j]
	}
	switch {
	case strings.HasPrefix(typ, "unit"):
		neg := ""
		if strings.HasPrefix(typ, "unitWithNegative") {
			neg = "-|"
		}
		units := strings.Split(args, ",")
		count := "1"
		if i, j := strings.IndexByte(typ, '{'), strings.IndexByte(typ, '}'); i >= 0 && j > i {
			count = typ[i+1 : j]
		}
		auto := ""
		var quoted []string
		for _, u := range units {
			if u == "auto" {
				auto = "|auto"
				continue
			}
			quoted = append(quoted, regexp.QuoteMeta(u))
		}
		re := regexp.MustCompile(`^(((` + neg + `\d|,|\.){1,}(` + strings.Join(quoted, "|") + `)|0` + auto + `)( )?){` + count + `}$`)
		return re.MatchString
	case strings.HasPrefix(typ, "enum"):
		opts := strings.Split(args, ",")
		return func(v string) bool {
			for _, o := range opts {
				if v == o {
					return true
				}
			}
			return false
		}
	case typ == "color":
		return func(v string) bool {
			return rgbaRe.MatchString(v) || rgbRe.MatchString(v) || hexRe.MatchString(v) || namedColors[v]
		}
	case typ == "boolean":
		return func(v string) bool { return v == "true" || v == "false" }
	case typ == "integer":
		return digitRe.MatchString
	default:
		return func(string) bool { return true }
	}
}

// expected describes what a type accepts, for error messages.
func expected(typ string) string {
	switch {
	case strings.HasPrefix(typ, "unit"):
		return "a length in " + strings.NewReplacer("unitWithNegative(", "", "unit(", "", ")", "", ",", ", ", "{", " (", "}", " values)").Replace(typ)
	case strings.HasPrefix(typ, "enum"):
		return "one of " + strings.TrimSuffix(strings.TrimPrefix(typ, "enum("), ")")
	case typ == "color":
		return "a colour (#rgb, #rrggbb, rgb(), rgba() or a CSS colour name)"
	case typ == "boolean":
		return "true or false"
	case typ == "integer":
		return "a number"
	}
	return typ
}

// shortHex is a three-digit colour, which MJML writes out in six digits.
var shortHex = regexp.MustCompile(`^#(\w)(\w)(\w)$`)

func normalizeColor(v string) string {
	return shortHex.ReplaceAllString(v, "#$1$1$2$2$3$3")
}

var namedColors = map[string]bool{}

func init() {
	for _, c := range []string{
		"aliceblue", "antiquewhite", "aqua", "aquamarine", "azure", "beige", "bisque", "black",
		"blanchedalmond", "blue", "blueviolet", "brown", "burlywood", "cadetblue", "chartreuse",
		"chocolate", "coral", "cornflowerblue", "cornsilk", "crimson", "cyan", "darkblue", "darkcyan",
		"darkgoldenrod", "darkgray", "darkgreen", "darkgrey", "darkkhaki", "darkmagenta",
		"darkolivegreen", "darkorange", "darkorchid", "darkred", "darksalmon", "darkseagreen",
		"darkslateblue", "darkslategray", "darkslategrey", "darkturquoise", "darkviolet", "deeppink",
		"deepskyblue", "dimgray", "dimgrey", "dodgerblue", "firebrick", "floralwhite", "forestgreen",
		"fuchsia", "gainsboro", "ghostwhite", "gold", "goldenrod", "gray", "green", "greenyellow", "grey",
		"honeydew", "hotpink", "indianred", "indigo", "inherit", "ivory", "khaki", "lavender",
		"lavenderblush", "lawngreen", "lemonchiffon", "lightblue", "lightcoral", "lightcyan",
		"lightgoldenrodyellow", "lightgray", "lightgreen", "lightgrey", "lightpink", "lightsalmon",
		"lightseagreen", "lightskyblue", "lightslategray", "lightslategrey", "lightsteelblue",
		"lightyellow", "lime", "limegreen", "linen", "magenta", "maroon", "mediumaquamarine",
		"mediumblue", "mediumorchid", "mediumpurple", "mediumseagreen", "mediumslateblue",
		"mediumspringgreen", "mediumturquoise", "mediumvioletred", "midnightblue", "mintcream",
		"mistyrose", "moccasin", "navajowhite", "navy", "oldlace", "olive", "olivedrab", "orange",
		"orangered", "orchid", "palegoldenrod", "palegreen", "paleturquoise", "palevioletred",
		"papayawhip", "peachpuff", "peru", "pink", "plum", "powderblue", "purple", "rebeccapurple", "red",
		"rosybrown", "royalblue", "saddlebrown", "salmon", "sandybrown", "seagreen", "seashell", "sienna",
		"silver", "skyblue", "slateblue", "slategray", "slategrey", "snow", "springgreen", "steelblue",
		"tan", "teal", "thistle", "tomato", "transparent", "turquoise", "violet", "wheat", "white",
		"whitesmoke", "yellow", "yellowgreen",
	} {
		namedColors[c] = true
	}
}
