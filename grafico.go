package main

import (
	"fmt"
	"strings"
)

// graficoSVG is deterministic: same demo fleet, same bytes.
func graficoSVG() string {
	s, _ := Monitor(DemoFleet())
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="960" height="520" viewBox="0 0 960 520">` + "\n")
	b.WriteString(`<rect width="960" height="520" fill="#04141d"/><text x="36" y="44" fill="#e8fbff" font-family="sans-serif" font-size="24" font-weight="700">ARA 1040 — Wind power curve &amp; demo fleet</text>` + "\n")
	b.WriteString(`<text x="36" y="70" fill="#8fd8e8" font-family="sans-serif" font-size="13">Cut-in 3 m/s · rated 12 m/s · cut-out 25 m/s · fictional data, 2026-12-17</text>` + "\n")
	// Power curve (left): x 60..520 maps 0..28 m/s, y 430..120 maps 0..3000 kW
	b.WriteString(`<line x1="60" y1="430" x2="520" y2="430" stroke="#1e5a6e"/><line x1="60" y1="120" x2="60" y2="430" stroke="#1e5a6e"/>` + "\n")
	var pts []string
	ref := Turbine{RatedKW: 3000, CutInMS: 3, RatedMS: 12, CutOutMS: 25, Status: "online"}
	for v := 0.0; v <= 28.001; v += 0.5 {
		ref.WindMS = v
		x := 60 + v/28*460
		y := 430 - PowerCurveKW(ref)/3000*310
		pts = append(pts, fmt.Sprintf("%.1f,%.1f", x, y))
	}
	fmt.Fprintf(&b, `<polyline fill="none" stroke="#22d3ee" stroke-width="3" points="%s"/>`+"\n", strings.Join(pts, " "))
	for _, t := range s.Turbines {
		x := 60 + t.WindMS/28*460
		y := 430 - t.PowerKW/3000*310
		color := "#22d3ee"
		if t.State == "cut_out" {
			color = "#fb7185"
		} else if t.Status != "online" {
			color = "#fbbf24"
		}
		fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="6" fill="%s"/><text x="%.1f" y="%.1f" fill="#dff7ff" font-family="sans-serif" font-size="11">%s</text>`+"\n", x, y, color, x+8, y-6, t.ID)
	}
	b.WriteString(`<text x="60" y="458" fill="#8fd8e8" font-family="sans-serif" font-size="12">wind m/s →</text><text x="60" y="108" fill="#8fd8e8" font-family="sans-serif" font-size="12">kW per turbine</text>` + "\n")
	// Fleet bars (right)
	b.WriteString(`<text x="570" y="108" fill="#e8fbff" font-family="sans-serif" font-size="15" font-weight="700">Demo fleet output (kW)</text>` + "\n")
	for i, t := range s.Turbines {
		y := 130 + i*38
		w := t.PowerKW / 3000 * 300
		color := "#22d3ee"
		if t.PowerKW == 0 {
			color = "#475569"
		}
		fmt.Fprintf(&b, `<text x="570" y="%d" fill="#dff7ff" font-family="sans-serif" font-size="12">%s</text><rect x="610" y="%d" width="%.1f" height="18" rx="6" fill="%s"/><text x="%.1f" y="%d" fill="#8fd8e8" font-family="sans-serif" font-size="12">%.0f</text>`+"\n",
			y+14, t.ID, y, w, color, 618+w, y+14, t.PowerKW)
	}
	fmt.Fprintf(&b, `<text x="36" y="492" fill="#e8fbff" font-family="sans-serif" font-size="14">Fleet %.2f MW · capacity factor %.1f%% · availability %.1f%% · alerts %d critical / %d warning / %d info</text>`+"\n",
		s.PowerMW, s.CapacityFactor, s.AvailabilityPct, s.AlertCounts["critical"], s.AlertCounts["warning"], s.AlertCounts["info"])
	b.WriteString("</svg>\n")
	return b.String()
}
