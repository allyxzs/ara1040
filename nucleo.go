package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Turbine is one wind turbine reading. All values are supplied by the user;
// ARA 1040 never contacts a real SCADA system.
type Turbine struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	RatedKW   float64 `json:"rated_kw"`
	CutInMS   float64 `json:"cut_in_ms"`
	RatedMS   float64 `json:"rated_ms"`
	CutOutMS  float64 `json:"cut_out_ms"`
	WindMS    float64 `json:"wind_ms"`
	Status    string  `json:"status"` // online | offline | maintenance
	Vibration float64 `json:"vibration_mm_s,omitempty"`
	TempC     float64 `json:"temp_c,omitempty"`
}

type FleetInput struct {
	Turbines []Turbine `json:"turbines"`
}

type Alert struct {
	TurbineID string `json:"turbine_id"`
	Level     string `json:"level"` // critical | warning | info
	Code      string `json:"code"`
	Message   string `json:"message"`
}

type TurbineResult struct {
	Turbine
	PowerKW        float64 `json:"power_kw"`
	CapacityFactor float64 `json:"capacity_factor_pct"`
	State          string  `json:"state"` // generating|rated|below_cut_in|cut_out|offline|maintenance
	Alerts         []Alert `json:"alerts"`
}

type FleetSummary struct {
	Turbines        []TurbineResult `json:"turbines"`
	Total           int             `json:"total"`
	Online          int             `json:"online"`
	Offline         int             `json:"offline"`
	Maintenance     int             `json:"maintenance"`
	Generating      int             `json:"generating"`
	InstalledKW     float64         `json:"installed_kw"`
	PowerKW         float64         `json:"power_kw"`
	PowerMW         float64         `json:"power_mw"`
	CapacityFactor  float64         `json:"capacity_factor_pct"`
	AvailabilityPct float64         `json:"availability_pct"`
	AvgWindMS       float64         `json:"avg_wind_ms"`
	MaxWindMS       float64         `json:"max_wind_ms"`
	Energy24hKWh    float64         `json:"energy_24h_kwh_if_constant"`
	Alerts          []Alert         `json:"alerts"`
	AlertCounts     map[string]int  `json:"alert_counts"`
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

// PowerCurveKW is the classic three-region curve: zero below cut-in,
// cubic growth to rated power, flat at rated, zero at/above cut-out
// (protective shutdown). Non-online turbines produce zero.
func PowerCurveKW(t Turbine) float64 {
	if t.Status != "online" || t.WindMS < t.CutInMS || t.WindMS >= t.CutOutMS {
		return 0
	}
	if t.WindMS >= t.RatedMS {
		return t.RatedKW
	}
	num := math.Pow(t.WindMS, 3) - math.Pow(t.CutInMS, 3)
	den := math.Pow(t.RatedMS, 3) - math.Pow(t.CutInMS, 3)
	if den <= 0 {
		return 0
	}
	return t.RatedKW * num / den
}

func turbineState(t Turbine, power float64) string {
	switch t.Status {
	case "offline":
		return "offline"
	case "maintenance":
		return "maintenance"
	}
	if t.WindMS >= t.CutOutMS {
		return "cut_out"
	}
	if t.WindMS < t.CutInMS {
		return "below_cut_in"
	}
	if t.WindMS >= t.RatedMS {
		return "rated"
	}
	_ = power
	return "generating"
}

func alertsFor(t Turbine) []Alert {
	var out []Alert
	add := func(level, code, msg string) {
		out = append(out, Alert{TurbineID: t.ID, Level: level, Code: code, Message: msg})
	}
	switch t.Status {
	case "offline":
		add("warning", "offline", t.ID+" is offline and not generating")
	case "maintenance":
		add("info", "maintenance", t.ID+" is under maintenance")
	}
	if t.Status == "online" && t.WindMS >= t.CutOutMS {
		add("critical", "cut_out", fmt.Sprintf("%s shut down: wind %.1f m/s at/above cut-out %.1f m/s", t.ID, t.WindMS, t.CutOutMS))
	} else if t.WindMS >= 20 {
		add("warning", "high_wind", fmt.Sprintf("%s high wind %.1f m/s, approaching cut-out", t.ID, t.WindMS))
	}
	if t.Status == "online" && t.WindMS < t.CutInMS {
		add("info", "below_cut_in", fmt.Sprintf("%s below cut-in (%.1f < %.1f m/s)", t.ID, t.WindMS, t.CutInMS))
	}
	if t.Vibration >= 7.1 {
		add("critical", "vibration", fmt.Sprintf("%s vibration %.1f mm/s is high", t.ID, t.Vibration))
	} else if t.Vibration >= 4.5 {
		add("warning", "vibration", fmt.Sprintf("%s vibration %.1f mm/s elevated", t.ID, t.Vibration))
	}
	if t.TempC >= 90 {
		add("critical", "temperature", fmt.Sprintf("%s temperature %.0f°C is high", t.ID, t.TempC))
	} else if t.TempC >= 75 {
		add("warning", "temperature", fmt.Sprintf("%s temperature %.0f°C elevated", t.ID, t.TempC))
	}
	if out == nil {
		out = []Alert{}
	}
	return out
}

func validateFleet(in FleetInput) error {
	if len(in.Turbines) == 0 {
		return fmt.Errorf("turbines: at least one turbine is required")
	}
	if len(in.Turbines) > 500 {
		return fmt.Errorf("turbines: at most 500 per request")
	}
	seen := map[string]bool{}
	for i, t := range in.Turbines {
		if strings.TrimSpace(t.ID) == "" {
			return fmt.Errorf("turbines[%d].id is required", i)
		}
		if seen[t.ID] {
			return fmt.Errorf("duplicate turbine id %q", t.ID)
		}
		seen[t.ID] = true
		if t.RatedKW <= 0 || t.RatedKW > 20000 {
			return fmt.Errorf("%s: rated_kw must be in (0, 20000]", t.ID)
		}
		if !(t.CutInMS > 0 && t.CutInMS < t.RatedMS && t.RatedMS < t.CutOutMS && t.CutOutMS <= 60) {
			return fmt.Errorf("%s: require 0 < cut_in_ms < rated_ms < cut_out_ms <= 60", t.ID)
		}
		if t.WindMS < 0 || t.WindMS > 80 || math.IsNaN(t.WindMS) {
			return fmt.Errorf("%s: wind_ms must be in [0, 80]", t.ID)
		}
		switch t.Status {
		case "online", "offline", "maintenance":
		default:
			return fmt.Errorf("%s: status must be online, offline or maintenance", t.ID)
		}
		if t.Vibration < 0 || t.TempC < -50 || t.TempC > 200 {
			return fmt.Errorf("%s: vibration_mm_s/temp_c out of range", t.ID)
		}
	}
	return nil
}

func Monitor(in FleetInput) (FleetSummary, error) {
	if err := validateFleet(in); err != nil {
		return FleetSummary{}, err
	}
	s := FleetSummary{Total: len(in.Turbines), Alerts: []Alert{}, AlertCounts: map[string]int{"critical": 0, "warning": 0, "info": 0}}
	var windSum float64
	for _, t := range in.Turbines {
		if t.Name == "" {
			t.Name = t.ID
		}
		p := PowerCurveKW(t)
		al := alertsFor(t)
		r := TurbineResult{Turbine: t, PowerKW: round2(p), State: turbineState(t, p), Alerts: al}
		if t.RatedKW > 0 {
			r.CapacityFactor = round2(p / t.RatedKW * 100)
		}
		s.Turbines = append(s.Turbines, r)
		s.InstalledKW += t.RatedKW
		s.PowerKW += p
		windSum += t.WindMS
		if t.WindMS > s.MaxWindMS {
			s.MaxWindMS = t.WindMS
		}
		switch t.Status {
		case "online":
			s.Online++
		case "offline":
			s.Offline++
		case "maintenance":
			s.Maintenance++
		}
		if p > 0 {
			s.Generating++
		}
		for _, a := range al {
			s.Alerts = append(s.Alerts, a)
			s.AlertCounts[a.Level]++
		}
	}
	rank := map[string]int{"critical": 0, "warning": 1, "info": 2}
	sort.SliceStable(s.Alerts, func(i, j int) bool {
		if rank[s.Alerts[i].Level] != rank[s.Alerts[j].Level] {
			return rank[s.Alerts[i].Level] < rank[s.Alerts[j].Level]
		}
		return s.Alerts[i].TurbineID < s.Alerts[j].TurbineID
	})
	s.PowerKW = round2(s.PowerKW)
	s.PowerMW = round2(s.PowerKW / 1000)
	s.InstalledKW = round2(s.InstalledKW)
	if s.InstalledKW > 0 {
		s.CapacityFactor = round2(s.PowerKW / s.InstalledKW * 100)
	}
	s.AvailabilityPct = round2(float64(s.Online) / float64(s.Total) * 100)
	s.AvgWindMS = round2(windSum / float64(s.Total))
	s.MaxWindMS = round2(s.MaxWindMS)
	s.Energy24hKWh = round2(s.PowerKW * 24)
	return s, nil
}

func DemoFleet() FleetInput {
	mk := func(id, name string, rated, wind float64, status string, vib, temp float64) Turbine {
		return Turbine{ID: id, Name: name, RatedKW: rated, CutInMS: 3, RatedMS: 12, CutOutMS: 25, WindMS: wind, Status: status, Vibration: vib, TempC: temp}
	}
	return FleetInput{Turbines: []Turbine{
		mk("T01", "Serra Alta 01", 3000, 11.4, "online", 2.1, 58),
		mk("T02", "Serra Alta 02", 3000, 12.8, "online", 2.4, 61),
		mk("T03", "Serra Alta 03", 2500, 8.2, "online", 5.0, 66),
		mk("T04", "Serra Alta 04", 2500, 21.6, "online", 3.8, 72),
		mk("T05", "Serra Alta 05", 3000, 26.1, "online", 4.1, 69),
		mk("T06", "Serra Alta 06", 2000, 2.4, "online", 1.2, 41),
		mk("T07", "Serra Alta 07", 2000, 9.7, "maintenance", 0, 35),
		mk("T08", "Serra Alta 08", 3000, 10.1, "offline", 0, 38),
	}}
}
