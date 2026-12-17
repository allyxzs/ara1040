package main

import (
	"math"
	"strings"
	"testing"
)

func base(wind float64, status string) Turbine {
	return Turbine{ID: "T1", RatedKW: 3000, CutInMS: 3, RatedMS: 12, CutOutMS: 25, WindMS: wind, Status: status}
}

func TestPowerCurveRegions(t *testing.T) {
	cases := []struct {
		wind float64
		want float64
	}{
		{0, 0}, {2.9, 0}, {3, 0}, {12, 3000}, {18, 3000}, {24.9, 3000}, {25, 0}, {30, 0},
	}
	for _, c := range cases {
		if got := PowerCurveKW(base(c.wind, "online")); math.Abs(got-c.want) > 0.01 {
			t.Errorf("wind %.1f: got %.2f want %.2f", c.wind, got, c.want)
		}
	}
	mid := PowerCurveKW(base(8, "online"))
	if mid <= 0 || mid >= 3000 {
		t.Errorf("cubic region should be between 0 and rated, got %.1f", mid)
	}
	if PowerCurveKW(base(7, "online")) >= mid {
		t.Error("power should grow with wind in cubic region")
	}
}

func TestNonOnlineProducesZero(t *testing.T) {
	for _, st := range []string{"offline", "maintenance"} {
		if got := PowerCurveKW(base(14, st)); got != 0 {
			t.Errorf("%s should produce 0, got %.1f", st, got)
		}
	}
}

func TestAlerts(t *testing.T) {
	s, err := Monitor(FleetInput{Turbines: []Turbine{
		func() Turbine { x := base(26, "online"); x.ID = "A"; return x }(),
		func() Turbine { x := base(21, "online"); x.ID = "B"; x.Vibration = 8; x.TempC = 95; return x }(),
		func() Turbine { x := base(10, "maintenance"); x.ID = "C"; return x }(),
		func() Turbine { x := base(10, "offline"); x.ID = "D"; return x }(),
		func() Turbine { x := base(2, "online"); x.ID = "E"; return x }(),
	}})
	if err != nil {
		t.Fatal(err)
	}
	if s.AlertCounts["critical"] < 3 {
		t.Errorf("expected >=3 critical (cut-out, vibration, temp), got %v", s.AlertCounts)
	}
	if s.Alerts[0].Level != "critical" {
		t.Error("alerts must be sorted most severe first")
	}
	codes := map[string]bool{}
	for _, a := range s.Alerts {
		codes[a.Code] = true
	}
	for _, want := range []string{"cut_out", "high_wind", "vibration", "temperature", "maintenance", "offline", "below_cut_in"} {
		if !codes[want] {
			t.Errorf("missing alert code %s", want)
		}
	}
}

func TestFleetSummaryDemo(t *testing.T) {
	s, err := Monitor(DemoFleet())
	if err != nil {
		t.Fatal(err)
	}
	if s.Total != 8 || s.Online != 6 || s.Offline != 1 || s.Maintenance != 1 {
		t.Errorf("counts wrong: %+v", s)
	}
	if s.InstalledKW != 21000 {
		t.Errorf("installed = %.0f, want 21000", s.InstalledKW)
	}
	if s.PowerKW <= 0 || s.CapacityFactor <= 0 || s.CapacityFactor > 100 {
		t.Errorf("power/cf implausible: %.1f kW %.1f%%", s.PowerKW, s.CapacityFactor)
	}
	if math.Abs(s.Energy24hKWh-s.PowerKW*24) > 0.1 {
		t.Error("24h energy must be power*24")
	}
	// T05 cut-out, T06 below cut-in, T07 maintenance, T08 offline => 4 generating
	if s.Generating != 4 {
		t.Errorf("generating = %d, want 4", s.Generating)
	}
}

func TestValidation(t *testing.T) {
	bad := []FleetInput{
		{},
		{Turbines: []Turbine{base(10, "online"), base(10, "online")}}, // duplicate id
		{Turbines: []Turbine{{ID: "X", RatedKW: 0, CutInMS: 3, RatedMS: 12, CutOutMS: 25, Status: "online"}}},
		{Turbines: []Turbine{{ID: "X", RatedKW: 100, CutInMS: 12, RatedMS: 3, CutOutMS: 25, Status: "online"}}},
		{Turbines: []Turbine{func() Turbine { x := base(-1, "online"); return x }()}},
		{Turbines: []Turbine{base(10, "broken")}},
	}
	for i, in := range bad {
		if _, err := Monitor(in); err == nil {
			t.Errorf("case %d should fail validation", i)
		}
	}
}

func TestGraficoDeterministic(t *testing.T) {
	a, b := graficoSVG(), graficoSVG()
	if a != b || !strings.Contains(a, "ARA 1040") || !strings.Contains(a, "<polyline") {
		t.Error("grafico must be deterministic SVG with power curve")
	}
}

func TestFormatSummaryLanguages(t *testing.T) {
	s, _ := Monitor(DemoFleet())
	for lang, want := range map[string]string{"en": "Fleet power", "pt": "Potência da frota", "es": "Potencia de la flota"} {
		if out := formatSummary(s, lang); !strings.Contains(out, want) {
			t.Errorf("lang %s missing %q", lang, want)
		}
	}
	if parseLang([]string{"--lang", "pt"}) != "pt" || parseLang([]string{"--lang=es"}) != "es" || parseLang(nil) != "en" {
		t.Error("lang parsing wrong")
	}
}
