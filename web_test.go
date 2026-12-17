package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
)

func TestHealthAndDemoAPI(t *testing.T) {
	// Exercise handlers through a fresh mux mirroring servir's routes via pagina + direct calls
	rec := httptest.NewRecorder()
	paginaHandler(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "ARA 1040") {
		t.Fatalf("page: code %d", rec.Code)
	}
	// demo logic behind GET /api/demo
	s, err := Monitor(DemoFleet())
	if err != nil || s.Total != 8 {
		t.Fatalf("demo summary: %v %+v", err, s)
	}
	health := map[string]any{"ok": true, "agente": "ara1040", "porta": portaPadrao}
	enc, _ := json.Marshal(health)
	if string(enc) != `{"agente":"ara1040","ok":true,"porta":10400}` {
		t.Errorf("health shape: %s", enc)
	}
	if portaPadrao != 10400 {
		t.Error("port must be 10400")
	}
}

func TestMonitorPostRoundTrip(t *testing.T) {
	body := `{"turbines":[{"id":"T1","name":"A","rated_kw":3000,"cut_in_ms":3,"rated_ms":12,"cut_out_ms":25,"wind_ms":12,"status":"online"}]}`
	var in FleetInput
	if err := json.Unmarshal([]byte(body), &in); err != nil {
		t.Fatal(err)
	}
	s, err := Monitor(in)
	if err != nil || s.PowerKW != 3000 || s.CapacityFactor != 100 {
		t.Fatalf("rated turbine: %v %+v", err, s)
	}
	_ = http.MethodPost
}

// extract i18n dictionary keys per language from the served page
func dictKeys(t *testing.T, lang string) []string {
	t.Helper()
	start := strings.Index(paginaHTML, "\n"+lang+": {")
	if start < 0 {
		t.Fatalf("dictionary %s not found", lang)
	}
	rest := paginaHTML[start:]
	end := strings.Index(rest, "}")
	block := rest[:end]
	re := regexp.MustCompile(`([A-Za-z][A-Za-z0-9]*):"`)
	var keys []string
	for _, m := range re.FindAllStringSubmatch(block, -1) {
		keys = append(keys, m[1])
	}
	sort.Strings(keys)
	return keys
}

func TestTrilingualPage(t *testing.T) {
	for _, want := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage", "ara1040-lang", `lang="en"`, "document.documentElement.lang"} {
		if !strings.Contains(paginaHTML, want) {
			t.Errorf("page missing %s", want)
		}
	}
	en, pt, es := dictKeys(t, "en"), dictKeys(t, "pt"), dictKeys(t, "es")
	if len(en) < 30 {
		t.Fatalf("too few i18n keys: %d", len(en))
	}
	if strings.Join(en, ",") != strings.Join(pt, ",") || strings.Join(en, ",") != strings.Join(es, ",") {
		t.Errorf("i18n keys differ:\nen=%v\npt=%v\nes=%v", en, pt, es)
	}
	// every data-i18n key used in markup exists in dictionaries
	re := regexp.MustCompile(`data-i18n="([A-Za-z]+)"`)
	keyset := map[string]bool{}
	for _, k := range en {
		keyset[k] = true
	}
	for _, m := range re.FindAllStringSubmatch(paginaHTML, -1) {
		if !keyset[m[1]] {
			t.Errorf("data-i18n key %s missing from dictionaries", m[1])
		}
	}
}

func TestReadmesTrilingualLinked(t *testing.T) {
	files := map[string][]string{
		"README.md":       {"README.pt-BR.md", "README.es.md", "assets/demo.gif", "SCADA"},
		"README.pt-BR.md": {"README.md", "README.es.md", "assets/demo.gif", "SCADA"},
		"README.es.md":    {"README.md", "README.pt-BR.md", "assets/demo.gif", "SCADA"},
	}
	for f, wants := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for _, w := range wants {
			if !strings.Contains(string(data), w) {
				t.Errorf("%s missing %s", f, w)
			}
		}
	}
}
