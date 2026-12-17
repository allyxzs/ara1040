package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func servir(porta int) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/", paginaHandler)
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"ok": true, "agente": "ara1040", "porta": porta})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", 405)
			return
		}
		s, err := Monitor(DemoFleet())
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, s)
	})
	mux.HandleFunc("/api/monitor", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", 405)
			return
		}
		body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if err != nil {
			writeErr(w, err)
			return
		}
		var in FleetInput
		if err := json.Unmarshal(body, &in); err != nil {
			w.WriteHeader(400)
			writeJSON(w, map[string]any{"ok": false, "error": "invalid JSON: " + err.Error()})
			return
		}
		s, err := Monitor(in)
		if err != nil {
			w.WriteHeader(400)
			writeJSON(w, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		writeJSON(w, s)
	})
	addr := fmt.Sprintf("127.0.0.1:%d", porta)
	fmt.Printf("ARA 1040 Wind Energy Monitor at http://%s (Ctrl+C to stop)\n", addr)
	return http.ListenAndServe(addr, mux)
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(v)
}
func writeErr(w http.ResponseWriter, err error) {
	w.WriteHeader(500)
	writeJSON(w, map[string]any{"ok": false, "error": err.Error()})
}
func paginaHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	io.WriteString(w, paginaHTML)
}
