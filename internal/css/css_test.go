package css

import (
	"math"
	"testing"
)

func TestNum(t *testing.T) {
	// Variables, so the arithmetic is float64's, as JavaScript's is, not
	// Go's exact constant arithmetic.
	box, hundred, third, tenth, fifth := 608.0, 100.0, 3.0, 0.1, 0.2
	tests := []struct {
		in   float64
		want string
	}{
		{0, "0"},
		{math.Copysign(0, -1), "0"},
		{200, "200"},
		{550.0 / 3, "183.33333333333334"},
		{box * (hundred / third) / hundred, "202.66666666666669"},
		{tenth + fifth, "0.30000000000000004"},
		{-0.5, "-0.5"},
		{1e21, "1e+21"},
		{1.5e-7, "1.5e-7"},
		{math.NaN(), "NaN"},
		{math.Inf(1), "Infinity"},
	}
	for _, tt := range tests {
		if got := Num(tt.in); got != tt.want {
			t.Errorf("Num(%v) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestParse(t *testing.T) {
	tests := []struct {
		in         string
		int, float float64
	}{
		{"10px", 10, 10},
		{" 12.75%", 12, 12.75},
		{"-3em", -3, -3},
		{"+4", 4, 4},
		{".5", math.NaN(), 0.5},
		{"1e3px", 1, 1000},
		{"auto", math.NaN(), math.NaN()},
		{"", math.NaN(), math.NaN()},
		{"5.", 5, 5},
	}
	same := func(a, b float64) bool { return a == b || math.IsNaN(a) && math.IsNaN(b) }
	for _, tt := range tests {
		if got := ParseInt(tt.in); !same(got, tt.int) {
			t.Errorf("ParseInt(%q) = %v, want %v", tt.in, got, tt.int)
		}
		if got := ParseFloat(tt.in); !same(got, tt.float) {
			t.Errorf("ParseFloat(%q) = %v, want %v", tt.in, got, tt.float)
		}
	}
}

func TestWidth(t *testing.T) {
	tests := []struct {
		in    string
		float bool
		w     float64
		unit  string
	}{
		{"600px", false, 600, "px"},
		{"150.5px", true, 150, "px"},
		{"33.5%", true, 33.5, "%"},
		{"33.5%", false, 33, "%"},
		{"300", false, 300, "px"},
		{"1px 2px", false, 1, "px"},
	}
	for _, tt := range tests {
		w, unit := Width(tt.in, tt.float)
		if w != tt.w || unit != tt.unit {
			t.Errorf("Width(%q, %v) = %v %q, want %v %q", tt.in, tt.float, w, unit, tt.w, tt.unit)
		}
	}
}

func TestShorthand(t *testing.T) {
	tests := []struct {
		value, side string
		want        float64
	}{
		{"10px", "left", 10},
		{"10px 20px", "left", 20},
		{"10px 20px", "top", 10},
		{"1px 2px 3px", "bottom", 3},
		{"1px 2px 3px", "right", 2},
		{"1px 2px 3px 4px", "left", 4},
		{" 1px   2px ", "right", 2},
		{"5% 0", "top", 5},
	}
	for _, tt := range tests {
		if got := Shorthand(tt.value, tt.side); got != tt.want {
			t.Errorf("Shorthand(%q, %s) = %v, want %v", tt.value, tt.side, got, tt.want)
		}
	}
}

func TestBorder(t *testing.T) {
	for in, want := range map[string]float64{"1px solid #ccc": 1, "solid 3px red": 3, "none": 0, "0": 0, "#123 solid": 0} {
		if got := Border(in); got != want {
			t.Errorf("Border(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestLowerBreakpoint(t *testing.T) {
	if got := LowerBreakpoint("480px"); got != "479px" {
		t.Errorf("got %q", got)
	}
	if got := LowerBreakpoint("wide"); got != "wide" {
		t.Errorf("got %q", got)
	}
}
