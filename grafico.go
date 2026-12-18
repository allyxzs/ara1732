package main

import "fmt"

func GraficoSVG() string {
	r := Analyze(DemoInput())
	labels := []string{"Shooting efficiency", "Defensive solidity", "Transition threat", "Ball security"}
	out := fmt.Sprintf("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"760\" height=\"360\" viewBox=\"0 0 760 360\"><rect width=\"760\" height=\"360\" rx=\"24\" fill=\"#171106\"/><text x=\"40\" y=\"42\" fill=\"#fbbf24\" font-size=\"22\" font-weight=\"800\">ARA 1732 — Handball Playbook (demo)</text>")
	for i, m := range r.Metrics {
		scale := 1.0; if m.Raw > 100 { scale = 10 }
		w := clamp(m.Raw/scale*5.6, 4, 560)
		y := 70 + i*62
		out += fmt.Sprintf("<text x=\"40\" y=\"%d\" fill=\"#cbd5e1\" font-size=\"16\">%s</text><rect x=\"40\" y=\"%d\" width=\"%.1f\" height=\"20\" rx=\"10\" fill=\"#fbbf24\"/><text x=\"%.1f\" y=\"%d\" fill=\"#f4f7f5\" font-size=\"16\" font-weight=\"700\">%s</text>", y+18, labels[i], y+26, w, 52+w, y+42, m.V)
	}
	out += fmt.Sprintf("<text x=\"40\" y=\"340\" fill=\"#94a3b8\" font-size=\"14\">score %.1f/100 · deterministic offline demo · 2026-12-18</text></svg>\n", r.Score)
	return out
}
