package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

const versao = "1.0.0"
const portaPadrao = 10400

const ajuda = `ARA 1040 — Wind Energy Monitor / Monitor de Energia Eólica
Watch a wind farm's indicators and alerts, locally and privately.

Usage:
  ara1040 demo [--lang en|pt|es]       deterministic offline demo fleet
  ara1040 monitor <file.json> [--lang en|pt|es]
                                       analyse a fleet JSON (see exemplo/)
  ara1040 grafico [file]               power-curve + fleet SVG (default assets/grafico.svg)
  ara1040 serve [port]                 web UI at http://127.0.0.1:10400
  ara1040 --version                    show version
  ara1040 help                         this help

Local and private: binds only to 127.0.0.1, no network, no telemetry.
It does not replace a SCADA system or a qualified operator.
`

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		io.WriteString(os.Stdout, ajuda)
		return
	}
	switch args[0] {
	case "help", "-h", "--help", "ajuda":
		io.WriteString(os.Stdout, ajuda)
	case "versao", "--version", "-v", "version":
		fmt.Printf("ARA 1040 Wind Energy Monitor %s\n", versao)
	case "demo":
		lang := parseLang(args[1:])
		s, err := Monitor(DemoFleet())
		if err != nil {
			falhar(err)
		}
		fmt.Print(formatSummary(s, lang))
	case "monitor", "monitorar":
		rest, lang := extractLang(args[1:])
		if len(rest) < 1 {
			fmt.Fprintln(os.Stderr, "error: monitor needs a JSON file, e.g. exemplo/parque-exemplo.json")
			os.Exit(2)
		}
		data, err := os.ReadFile(rest[0])
		if err != nil {
			falhar(err)
		}
		var in FleetInput
		if err := json.Unmarshal(data, &in); err != nil {
			falhar(fmt.Errorf("invalid JSON: %w", err))
		}
		s, err := Monitor(in)
		if err != nil {
			falhar(err)
		}
		fmt.Print(formatSummary(s, lang))
		enc, _ := json.MarshalIndent(s, "", "  ")
		fmt.Println(string(enc))
	case "grafico", "chart":
		dest := "assets/grafico.svg"
		if len(args) > 1 {
			dest = args[1]
		}
		if err := os.WriteFile(dest, []byte(graficoSVG()), 0o644); err != nil {
			falhar(err)
		}
		fmt.Printf("chart written to %s\n", dest)
	case "serve", "servir":
		porta := portaPadrao
		if len(args) > 1 {
			var p int
			if _, err := fmt.Sscanf(args[1], "%d", &p); err != nil || p < 1 || p > 65535 {
				fmt.Fprintln(os.Stderr, "error: invalid port:", args[1])
				os.Exit(2)
			}
			porta = p
		}
		if err := servir(porta); err != nil {
			falhar(err)
		}
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n%s", args[0], ajuda)
		os.Exit(2)
	}
}

func falhar(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}

func parseLang(args []string) string {
	_, lang := extractLang(args)
	return lang
}

func extractLang(args []string) ([]string, string) {
	lang := "en"
	var rest []string
	for i := 0; i < len(args); i++ {
		if args[i] == "--lang" && i+1 < len(args) {
			lang = strings.ToLower(args[i+1])
			i++
		} else if strings.HasPrefix(args[i], "--lang=") {
			lang = strings.ToLower(strings.TrimPrefix(args[i], "--lang="))
		} else {
			rest = append(rest, args[i])
		}
	}
	if lang != "pt" && lang != "es" {
		lang = "en"
	}
	return rest, lang
}

var labels = map[string]map[string]string{
	"en": {"title": "ARA 1040 — Wind farm summary (reference date 2026-12-17, fictional data)", "power": "Fleet power", "installed": "installed", "capacity": "capacity factor", "avail": "availability", "wind": "avg wind", "alerts": "Alerts", "none": "none"},
	"pt": {"title": "ARA 1040 — Resumo do parque eólico (data de referência 2026-12-17, dados fictícios)", "power": "Potência da frota", "installed": "instalados", "capacity": "fator de capacidade", "avail": "disponibilidade", "wind": "vento médio", "alerts": "Alertas", "none": "nenhum"},
	"es": {"title": "ARA 1040 — Resumen del parque eólico (fecha de referencia 2026-12-17, datos ficticios)", "power": "Potencia de la flota", "installed": "instalados", "capacity": "factor de capacidad", "avail": "disponibilidad", "wind": "viento medio", "alerts": "Alertas", "none": "ninguna"},
}

func formatSummary(s FleetSummary, lang string) string {
	l := labels[lang]
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n", l["title"])
	fmt.Fprintf(&b, "%s: %.2f MW / %.0f kW %s · %s %.1f%% · %s %.1f%% · %s %.2f m/s\n",
		l["power"], s.PowerMW, s.InstalledKW, l["installed"], l["capacity"], s.CapacityFactor, l["avail"], s.AvailabilityPct, l["wind"], s.AvgWindMS)
	for _, t := range s.Turbines {
		fmt.Fprintf(&b, "  %s %-14s %5.1f m/s  %8.1f kW  %-14s %s\n", t.ID, t.Name, t.WindMS, t.PowerKW, t.State, t.Status)
	}
	fmt.Fprintf(&b, "%s: %d critical / %d warning / %d info\n", l["alerts"], s.AlertCounts["critical"], s.AlertCounts["warning"], s.AlertCounts["info"])
	if len(s.Alerts) == 0 {
		fmt.Fprintf(&b, "  (%s)\n", l["none"])
	}
	for _, a := range s.Alerts {
		fmt.Fprintf(&b, "  [%s] %s\n", a.Level, a.Message)
	}
	return b.String()
}
