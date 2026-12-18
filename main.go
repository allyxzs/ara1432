package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

const port = 14320

func printResult(r Result, in Input, isDemo bool) {
	if isDemo {
		fmt.Println("ARA 1432 — Interstellar Probe Planner (demo, 2026-12-18)")
	} else {
		fmt.Println("ARA 1432 — Interstellar Probe Planner")
	}
	fmt.Printf("%.2fc to %.2f ly · %.0f kg · launch %.0f\n", in.Beta, in.DistanceLy, in.MassKg, in.LaunchYear)
	for _, row := range r.Rows {
		fmt.Printf("- %-28s %s\n", row.Label, row.Value)
	}
	m := r.Metrics
	fmt.Printf("earth %.1f yr · ship %.1f yr · gamma %.3f · arrival %.0f · signal delay %.2f yr · kinetic energy %.0f TJ\n",
		m["earth_years"], m["ship_years"], m["gamma"], m["arrival"], m["delay"], m["energy_tj"])
	fmt.Println("verdict:", r.Verdict[2:])
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			writeJSON(w, 404, map[string]string{"error": "not found"})
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, Page)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"ok": true, "agente": "ara1432", "porta": port})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, Demo())
	})
	mux.HandleFunc("/api/plan", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, 405, map[string]string{"error": "POST only"})
			return
		}
		var in Input
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		res, err := Plan(in)
		if err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, res)
	})
	return mux
}

func main() {
	args := os.Args[1:]
	cmd := ""
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version":
		fmt.Println("ara1432 1.0.0")
	case "demo":
		printResult(Demo(), DemoInput, true)
	case "plan":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "error: plan needs a JSON file")
			os.Exit(1)
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		var in Input
		if err := json.Unmarshal(data, &in); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		res, err := Plan(in)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		printResult(res, in, false)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(GraficoSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		fmt.Printf("ARA 1432 at http://127.0.0.1:%d\n", port)
		if err := http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", port), handler()); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
	case "", "-h", "--help":
		fmt.Println("usage: ara1432 demo | plan <file.json> | grafico [out.svg] | serve | --version")
	default:
		fmt.Fprintln(os.Stderr, "unknown command:", cmd)
		os.Exit(2)
	}
}
