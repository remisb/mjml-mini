// Package css holds the small CSS helpers MJML's components use: the
// padding and border shorthands, width parsing, and JavaScript's number
// parsing and printing, which decide every width MJML writes.
//
// MJML computes widths with parseInt, parseFloat and string templates, so a
// width of 600px split in three prints as 200px but 550px as
// 183.33333333333334px. Reproducing those numbers exactly is what keeps the
// output's widths and media queries equal to MJML's.
package css

import (
	"math"
	"regexp"
	"strconv"
	"strings"
)

// isJSSpace reports whether r is whitespace to JavaScript's trim and parseInt.
func isJSSpace(r rune) bool {
	switch r {
	case '\t', '\n', '\v', '\f', '\r', ' ', '\u00a0', '\u1680', '\u2028', '\u2029', '\u202f', '\u205f', '\u3000', '\ufeff':
		return true
	}
	return r >= '\u2000' && r <= '\u200a'
}

// Trim removes leading and trailing whitespace as String.prototype.trim does.
func Trim(s string) string { return strings.TrimFunc(s, isJSSpace) }

func trimLeft(s string) string { return strings.TrimLeftFunc(s, isJSSpace) }

// ParseInt is JavaScript's parseInt(s, 10): leading whitespace, an optional
// sign and the digits that follow. It returns NaN when there are none.
func ParseInt(s string) float64 {
	s = trimLeft(s)
	neg := false
	if s != "" && (s[0] == '+' || s[0] == '-') {
		neg = s[0] == '-'
		s = s[1:]
	}
	n := 0
	for n < len(s) && s[n] >= '0' && s[n] <= '9' {
		n++
	}
	if n == 0 {
		return math.NaN()
	}
	v, _ := strconv.ParseFloat(s[:n], 64)
	if neg {
		v = -v
	}
	return v
}

// ParseFloat is JavaScript's parseFloat: the longest decimal literal at the
// start of s after whitespace, or NaN.
func ParseFloat(s string) float64 {
	s = trimLeft(s)
	i := 0
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		i++
	}
	if strings.HasPrefix(s[i:], "Infinity") {
		if s[0] == '-' {
			return math.Inf(-1)
		}
		return math.Inf(1)
	}
	digits := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
		digits++
	}
	if i < len(s) && s[i] == '.' {
		j := i + 1
		frac := 0
		for j < len(s) && s[j] >= '0' && s[j] <= '9' {
			j++
			frac++
		}
		if digits > 0 || frac > 0 {
			i = j
			digits += frac
		}
	}
	if digits == 0 {
		return math.NaN()
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		j := i + 1
		if j < len(s) && (s[j] == '+' || s[j] == '-') {
			j++
		}
		k := j
		for k < len(s) && s[k] >= '0' && s[k] <= '9' {
			k++
		}
		if k > j {
			i = k
		}
	}
	v, err := strconv.ParseFloat(s[:i], 64)
	if err != nil && !math.IsInf(v, 0) {
		return math.NaN()
	}
	return v
}

// Num prints f as JavaScript's String(f) does.
func Num(f float64) string {
	switch {
	case math.IsNaN(f):
		return "NaN"
	case math.IsInf(f, 1):
		return "Infinity"
	case math.IsInf(f, -1):
		return "-Infinity"
	case f == 0:
		return "0"
	}
	if a := math.Abs(f); a >= 1e21 || a < 1e-6 {
		// Go writes 1e-07 where JavaScript writes 1e-7.
		s := strconv.FormatFloat(f, 'e', -1, 64)
		mant, exp, _ := strings.Cut(s, "e")
		sign := exp[0]
		exp = strings.TrimLeft(exp[1:], "0")
		return mant + "e" + string(sign) + exp
	}
	return strconv.FormatFloat(f, 'f', -1, 64)
}

// Int prints the integer part of f as parseInt would leave it.
func Int(s string) string { return Num(ParseInt(s)) }

// Shorthand returns one side of a padding-like shorthand of one to four
// values, as MJML's shorthandParser does: parseInt of that value, so "10%"
// counts as 10.
func Shorthand(value, side string) float64 {
	fields := strings.Fields(Trim(value))
	if len(fields) > 4 {
		fields = fields[:4]
	}
	idx := -1
	switch len(fields) {
	case 2:
		idx = map[string]int{"top": 0, "bottom": 0, "left": 1, "right": 1}[side]
	case 3:
		idx = map[string]int{"top": 0, "left": 1, "right": 1, "bottom": 2}[side]
	case 4:
		idx = map[string]int{"top": 0, "right": 1, "bottom": 2, "left": 3}[side]
	}
	if idx < 0 {
		return ParseInt(value)
	}
	return ParseInt(fields[idx])
}

var borderWidth = regexp.MustCompile(`(?:^| )(\d+)`)

// Border returns the width of a border shorthand such as "1px solid #ccc":
// the first number that starts the value or follows a space, else 0.
func Border(value string) float64 {
	m := borderWidth.FindStringSubmatch(value)
	if m == nil {
		return 0
	}
	v := ParseInt(m[1])
	if math.IsNaN(v) || v == 0 {
		return 0
	}
	return v
}

var unitRe = regexp.MustCompile(`[\d.,]*(\D*)$`)

// Width splits a width such as "33.5%" into its number and unit, as MJML's
// widthParser does. Pixels are always parsed as integers; percentages keep
// their fraction when floatPercent is set. An empty unit is "px".
func Width(s string, floatPercent bool) (float64, string) {
	unit := ""
	if m := unitRe.FindStringSubmatch(s); m != nil {
		unit = m[1]
	}
	var v float64
	if unit == "%" && floatPercent {
		v = ParseFloat(s)
	} else {
		v = ParseInt(s)
	}
	if unit == "" {
		unit = "px"
	}
	return v, unit
}

// LowerBreakpoint returns the breakpoint one pixel narrower, as MJML's
// makeLowerBreakpoint does for max-width media queries.
func LowerBreakpoint(bp string) string {
	i := strings.IndexFunc(bp, func(r rune) bool { return r >= '0' && r <= '9' })
	if i < 0 {
		return bp
	}
	j := i
	for j < len(bp) && bp[j] >= '0' && bp[j] <= '9' {
		j++
	}
	n, _ := strconv.ParseFloat(bp[i:j], 64)
	return Num(n-1) + "px"
}

// Decl is one declaration of an inline style.
type Decl struct{ Prop, Value string }

// Declarations splits an inline style into its declarations, lower-casing
// property names and trimming values. Empty declarations are skipped.
func Declarations(style string) []Decl {
	var out []Decl
	for part := range strings.SplitSeq(style, ";") {
		prop, value, ok := strings.Cut(part, ":")
		prop = strings.ToLower(strings.TrimSpace(prop))
		if !ok || prop == "" {
			continue
		}
		out = append(out, Decl{prop, strings.Join(strings.Fields(value), " ")})
	}
	return out
}
