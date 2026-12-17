package main

import "fmt"

// Deterministic SVG: reconnect scores as pink balloons/bars.
func ChartSVG(in Checkin) string {
	s, _ := SupportPlan(in)
	out := "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 760 360\" font-family=\"sans-serif\">\n" +
		"<rect width=\"760\" height=\"360\" fill=\"#1c0512\"/>\n" +
		"<text x=\"36\" y=\"42\" fill=\"#fff0f6\" font-size=\"24\" font-weight=\"700\">ARA 1188 — Loneliness Support</text>\n" +
		"<text x=\"36\" y=\"68\" fill=\"#f3b8d0\" font-size=\"14\">reconnect score = closeness x10 + days since contact (demo, 2026-12-17)</text>\n"
	for i, p := range s.Reconnect {
		y := 100 + i*58
		w := p.Score / 80 * 430
		out += fmt.Sprintf("<ellipse cx=\"70\" cy=\"%d\" rx=\"20\" ry=\"24\" fill=\"#ff2e88\"/>\n", y+14)
		out += fmt.Sprintf("<text x=\"106\" y=\"%d\" fill=\"#fff0f6\" font-size=\"16\">%s</text>\n", y+20, p.Name)
		out += fmt.Sprintf("<rect x=\"230\" y=\"%d\" width=\"%.1f\" height=\"26\" rx=\"13\" fill=\"#f472b6\"/>\n", y, w)
		out += fmt.Sprintf("<text x=\"%.1f\" y=\"%d\" fill=\"#fff0f6\" font-size=\"15\">%.0f</text>\n", 242+w, y+19, p.Score)
	}
	return out + "</svg>\n"
}
