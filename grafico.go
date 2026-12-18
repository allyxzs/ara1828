package main

import (
	"fmt"
	"strings"
)

// GraficoSVG renders the deterministic hourly UV chart of the demo.
func GraficoSVG() string {
	in := demoInput()
	var bars strings.Builder
	for h := 8; h <= 18; h++ {
		uv := UVAt(in.UVIndex, h)
		height := uv / 10 * 240
		x := 60 + (h-8)*62
		fmt.Fprintf(&bars, "<rect x=\"%d\" y=\"%.0f\" width=\"42\" height=\"%.0f\" rx=\"8\" fill=\"#fde68a\"/>"+
			"<text x=\"%d\" y=\"352\" fill=\"#cbd5e1\" font-size=\"16\" text-anchor=\"middle\">%dh</text>"+
			"<text x=\"%d\" y=\"%.0f\" fill=\"#eef4ff\" font-size=\"15\" font-weight=\"700\" text-anchor=\"middle\">%.1f</text>",
			x, 330-height, height, x+21, h, x+21, 318-height, uv)
	}
	return fmt.Sprintf("<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 780 400\">"+
		"<rect width=\"780\" height=\"400\" rx=\"24\" fill=\"#0a1020\"/>"+
		"<text x=\"40\" y=\"52\" fill=\"#eef4ff\" font-size=\"26\" font-weight=\"800\" font-family=\"sans-serif\">ARA 1828 — demo hourly UV index</text>"+
		"<g font-family=\"sans-serif\">%s</g></svg>\n", bars.String())
}
