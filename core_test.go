package main

import (
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestGamma(t *testing.T) {
	if math.Abs(Gamma(0)-1) > 1e-12 {
		t.Fatal("gamma(0) must be 1")
	}
	if math.Abs(Gamma(0.6)-1.25) > 1e-9 {
		t.Fatalf("gamma(0.6)=%v want 1.25", Gamma(0.6))
	}
}

func TestDemoNumbers(t *testing.T) {
	m := Demo().Metrics
	if m["earth_years"] != 21.2 || m["ship_years"] != 20.8 {
		t.Fatalf("years earth=%v ship=%v", m["earth_years"], m["ship_years"])
	}
	if m["gamma"] != 1.021 || m["arrival"] != 2061 || m["delay"] != 4.24 {
		t.Fatalf("metrics=%v", m)
	}
	if m["energy_tj"] <= 0 {
		t.Fatalf("energy must be positive: %v", m)
	}
}

func TestDilationHelpsShipClock(t *testing.T) {
	fast, _ := Plan(Input{Beta: 0.9, DistanceLy: 4.24, MassKg: 100, LaunchYear: 2040})
	if fast.Metrics["ship_years"] >= fast.Metrics["earth_years"]/2 {
		t.Fatalf("ship years should shrink hard at 0.9c: %v", fast.Metrics)
	}
	if fast.Verdict != "v_relativistic" {
		t.Fatalf("verdict=%s", fast.Verdict)
	}
}

func TestVerdicts(t *testing.T) {
	slow, _ := Plan(Input{Beta: 0.02, DistanceLy: 4.24, MassKg: 100, LaunchYear: 2040})
	if slow.Verdict != "v_slow" {
		t.Fatalf("verdict=%s", slow.Verdict)
	}
	if Demo().Verdict != "v_fast" {
		t.Fatalf("demo verdict=%s", Demo().Verdict)
	}
}

func TestValidation(t *testing.T) {
	for _, in := range []Input{
		{Beta: 1, DistanceLy: 4, MassKg: 1, LaunchYear: 2040},
		{Beta: 0.2, DistanceLy: 0, MassKg: 1, LaunchYear: 2040},
		{Beta: 0.2, DistanceLy: 4, MassKg: 0, LaunchYear: 2040},
	} {
		if _, err := Plan(in); err == nil {
			t.Fatalf("expected error for %+v", in)
		}
	}
}

func TestDestinationsOrdered(t *testing.T) {
	for i := 1; i < len(Destinations); i++ {
		if Destinations[i].Ly <= Destinations[i-1].Ly {
			t.Fatal("destinations must be ordered by distance")
		}
	}
	if len(Demo().Rows) != len(Destinations) {
		t.Fatal("one row per destination")
	}
}

func TestGraficoDeterministic(t *testing.T) {
	if GraficoSVG() != GraficoSVG() || !strings.Contains(GraficoSVG(), "ARA 1432") {
		t.Fatal("chart must be deterministic and labelled")
	}
}

func TestHTTP(t *testing.T) {
	srv := httptest.NewServer(handler())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("health: %v %v", resp, err)
	}
	var health map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&health)
	if health["agente"] != "ara1432" || health["porta"] != float64(14320) {
		t.Fatalf("health=%v", health)
	}
	resp, err = http.Post(srv.URL+"/api/plan", "application/json",
		strings.NewReader(`{"beta":0.2,"distance_ly":4.24,"mass_kg":1000,"launch_year":2040}`))
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("plan: %v %v", resp, err)
	}
}

func dictKeys(t *testing.T, lang string) map[string]bool {
	t.Helper()
	re := regexp.MustCompile(`"` + lang + `": \{(.*?)\}`)
	m := re.FindStringSubmatch(Page)
	if m == nil {
		t.Fatalf("missing dictionary %s", lang)
	}
	keys := map[string]bool{}
	for _, k := range regexp.MustCompile(`"([a-z_0-9]+)":`).FindAllStringSubmatch(m[1], -1) {
		keys[k[1]] = true
	}
	return keys
}

func TestTrilingual(t *testing.T) {
	en, pt, es := dictKeys(t, "en"), dictKeys(t, "pt"), dictKeys(t, "es")
	if len(en) < 20 || len(en) != len(pt) || len(en) != len(es) {
		t.Fatalf("key counts en=%d pt=%d es=%d", len(en), len(pt), len(es))
	}
	for k := range en {
		if !pt[k] || !es[k] {
			t.Fatalf("key %s missing in pt/es", k)
		}
	}
	for _, token := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`,
		`localStorage.getItem("ara1432-lang")||"en"`, `<html lang="en">`} {
		if !strings.Contains(Page, token) {
			t.Fatalf("page missing %s", token)
		}
	}
}

func TestReadmesLink(t *testing.T) {
	for _, name := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, other := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
			if !strings.Contains(string(data), other) {
				t.Fatalf("%s lacks link to %s", name, other)
			}
		}
	}
}
