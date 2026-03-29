package humanize

/*
Slightly adapted from the source to fit go-humanize.

Author: https://github.com/gorhill
Source: https://gist.github.com/gorhill/5285193

*/

var (
	renderFloatPrecisionMultipliers = [...]float64{
		1,
		10,
		100,
		1000,
		10000,
		100000,
		1000000,
		10000000,
		100000000,
		1000000000,
	}

	renderFloatPrecisionRounders = [...]float64{
		0.5,
		0.05,
		0.005,
		0.0005,
		0.00005,
		0.000005,
		0.0000005,
		0.00000005,
		0.000000005,
		0.0000000005,
	}
)

// FormatFloat produces a formatted number as string based on the following user-specified criteria:
// * thousands separator
// * decimal separator
// * decimal precision
//
// Usage: s := RenderFloat(format, n)
// The format parameter tells how to render the number n.
//
// See examples: http://play.golang.org/p/LXc1Ddm1lJ
//
// Examples of format strings, given n = 12345.6789:
// "#,###.##" => "12,345.67"
// "#,###." => "12,345"
// "#,###" => "12345,678"
// "#\u202F###,##" => "12 345,68"
// "#.###,###### => 12.345,678900
// "" (aka default format) => 12,345.67
//
// The highest precision allowed is 9 digits after the decimal symbol.
// There is also a version for integer number, FormatInteger(),
// which is convenient for calls within template.
func FormatFloat(format string, n float64) string {
	var _ = "STUB: not implemented"
	return "" // Special cases:
	//   NaN = "NaN"
	//   +Inf = "+Infinity"
	//   -Inf = "-Infinity"

	// default format

	// If there is an explicit format directive,
	// then default values are these:

	// collect indices of meaningful formatting directives

	// Directive at index 0:
	//   Must be a '+'
	//   Raise an error if not the case
	// index: 0123456789
	//        +0.000,000
	//        +000,000.0
	//        +0000.00
	//        +0000

	// Two directives:
	//   First is thousands separator
	//   Raise an error if not followed by 3-digit
	// 0123456789
	// 0.000,000
	// 000,000.00

	// One directive:
	//   Directive is decimal separator
	//   The number of digit-specifier following the separator indicates wanted precision
	// 0123456789
	// 0.00
	// 000,0000

	// generate sign part

	// split number into integer and fractional parts

	// generate integer part string

	// add thousand separator if required

	// no fractional part, we can leave now

	// generate fractional part

	// may need padding

}

// FormatInteger produces a formatted number as string.
// See FormatFloat.
func FormatInteger(format string, n int) string {
	var _ = "STUB: not implemented"
	return ""
}
