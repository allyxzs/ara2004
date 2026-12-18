package main

import (
	"fmt"
	"strings"
)

// chartSVG renders the deterministic demo metrics as a bar chart.
func chartSVG() string {
	r, _ := compute(demoInput())
	max := 0.0
	for _, m := range r.Metrics {
		if m.Value > max {
			max = m.Value
		}
	}
	if max == 0 {
		max = 1
	}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 760 420"><rect width="760" height="420" fill="#070b14"/>`)
	b.WriteString(`<text x="36" y="46" font-family="sans-serif" font-size="24" font-weight="bold" fill="#eef4ff">ARA 2004 — Warehouse Robot Fleet Board</text>`)
	for i, m := range r.Metrics {
		y := 80 + i*52
		w := m.Value / max * 430
		if w < 2 {
			w = 2
		}
		fmt.Fprintf(&b, `<text x="36" y="%d" font-family="sans-serif" font-size="15" fill="#a9bcd4">%s</text>`, y+20, m.Key)
		fmt.Fprintf(&b, `<rect x="250" y="%d" width="%.2f" height="26" rx="8" fill="#818cf8"/>`, y, w)
		fmt.Fprintf(&b, `<text x="%.2f" y="%d" font-family="sans-serif" font-size="15" fill="#eef4ff">%.2f %s</text>`, 262+w, y+20, m.Value, m.Unit)
	}
	b.WriteString(`</svg>` + "\n")
	return b.String()
}
