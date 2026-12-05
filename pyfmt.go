package main

import (
	"math"
	"strconv"
	"strings"
)

// The original prints numbers with Python rules. These helpers give the same text.

// fixed formats v with n decimals, like Python "{:.nf}". Both round the exact binary value half to even.
func fixed(v float64, n int) string {
	return strconv.FormatFloat(v, 'f', n, 64)
}

// round1 rounds to one decimal like Python round(v, 1).
func round1(v float64) float64 {
	r, _ := strconv.ParseFloat(fixed(v, 1), 64)
	return r
}

// pyFloat gives the Python repr of a float: 3.0, 41.6, 1e+16, nan, inf.
func pyFloat(v float64) string {
	switch {
	case math.IsNaN(v):
		return "nan"
	case math.IsInf(v, 1):
		return "inf"
	case math.IsInf(v, -1):
		return "-inf"
	}
	a := math.Abs(v)
	if a == 0 || (a >= 1e-4 && a < 1e16) {
		s := strconv.FormatFloat(v, 'f', -1, 64)
		if !strings.Contains(s, ".") {
			s += ".0"
		}
		return s
	}
	return strconv.FormatFloat(v, 'e', -1, 64)
}

// pyRepr gives the Python repr of a parameter value.
func pyRepr(v any) string {
	switch x := v.(type) {
	case nil:
		return "None"
	case bool:
		if x {
			return "True"
		}
		return "False"
	case Num:
		if x.Float || math.IsNaN(x.V) || math.IsInf(x.V, 0) {
			return pyFloat(x.V)
		}
		return strconv.FormatFloat(x.V, 'f', -1, 64)
	case string:
		if strings.Contains(x, "'") && !strings.Contains(x, `"`) {
			return `"` + x + `"`
		}
		return "'" + strings.ReplaceAll(x, "'", `\'`) + "'"
	default:
		return "<unsupported value>"
	}
}

// pyStr gives the Python str of a parameter value (strings without quotes).
func pyStr(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return pyRepr(v)
}

// pyG formats v like Python "{:g}": 6 significant digits, no trailing zeros.
func pyG(v float64) string {
	switch {
	case math.IsNaN(v):
		return "nan"
	case math.IsInf(v, 1):
		return "inf"
	case math.IsInf(v, -1):
		return "-inf"
	}
	e := strconv.FormatFloat(v, 'e', 5, 64) // d.ddddde+XX, already rounded to 6 digits
	mant, expText, _ := strings.Cut(e, "e")
	exp, _ := strconv.Atoi(expText)
	if exp < -4 || exp >= 6 {
		return trimZeros(mant) + "e" + expText
	}
	return trimZeros(fixed(v, 5-exp))
}

func trimZeros(s string) string {
	if !strings.Contains(s, ".") {
		return s
	}
	s = strings.TrimRight(s, "0")
	return strings.TrimSuffix(s, ".")
}

// numText formats a parameter value for reports and diffs: numbers with pyG, text as is.
func numText(v any) string {
	if n, ok := v.(Num); ok {
		return pyG(n.V)
	}
	return pyStr(v)
}
