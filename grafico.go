package main

import (
	"fmt"
	"strings"
)

// ChartSVG renders the demo budget breakdown, deterministic byte-for-byte.
func ChartSVG(p Project) string {
	labels := map[string]string{
		"cast": "Cast", "crew": "Crew", "locations": "Locations",
		"props_costume": "Props & costume", "stock_post": "Stock & post", "contingency": "Contingency",
	}
	colors := []string{"#fdba74", "#fb923c", "#f97316", "#ea580c", "#ffedd5", "#c2410c"}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 460" role="img" aria-label="Demo budget breakdown">` + "\n")
	b.WriteString(`<rect width="880" height="460" fill="#17110b"/><text x="40" y="46" font-family="monospace" font-size="23" font-weight="700" fill="#fff7ed">ARA 1344 — Demo budget by category (%)</text>` + "\n")
	b.WriteString(fmt.Sprintf(`<text x="40" y="74" font-family="monospace" font-size="14" fill="#fdba74">%s · %s · %d shots · feasibility %d/100</text>`+"\n",
		p.Genre, p.Era, p.TotalShots, p.Feasibility))
	maxPct := 0.0
	for _, l := range p.BudgetLines {
		if l.Pct > maxPct {
			maxPct = l.Pct
		}
	}
	for i, l := range p.BudgetLines {
		y := 100 + i*56
		w := l.Pct / maxPct * 430
		b.WriteString(fmt.Sprintf(`<text x="40" y="%d" font-family="monospace" font-size="15" fill="#ffedd5">%s</text>`, y+22, labels[l.Category]))
		b.WriteString(fmt.Sprintf(`<rect x="230" y="%d" width="%.1f" height="32" rx="9" fill="%s"/>`, y, w, colors[i%len(colors)]))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%d" font-family="monospace" font-size="15" font-weight="700" fill="#ffffff">%.1f%% · %.0f</text>`+"\n", 242+w, y+22, l.Pct, l.Amount))
	}
	b.WriteString("</svg>\n")
	return b.String()
}
