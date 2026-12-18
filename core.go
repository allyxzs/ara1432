package main

import (
	"fmt"
	"math"
)

// ARA 1432 Interstellar Probe Planner — relativistic cruise core (stdlib only).

type Input struct {
	Beta       float64 `json:"beta"`
	DistanceLy float64 `json:"distance_ly"`
	MassKg     float64 `json:"mass_kg"`
	LaunchYear float64 `json:"launch_year"`
}

var DemoInput = Input{Beta: 0.2, DistanceLy: 4.24, MassKg: 1000, LaunchYear: 2040}

type Destination struct {
	Name string
	Ly   float64
}

var Destinations = []Destination{
	{"Proxima Centauri", 4.24},
	{"Barnard's Star", 5.96},
	{"Wolf 359", 7.86},
	{"Lalande 21185", 8.31},
	{"Sirius", 8.66},
	{"Tau Ceti", 11.91},
}

type Row struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

type Result struct {
	Metrics map[string]float64 `json:"metrics"`
	Verdict string             `json:"verdict"`
	Rows    []Row              `json:"rows"`
}

const c = 299792458.0 // m/s

func Gamma(beta float64) float64 { return 1 / math.Sqrt(1-beta*beta) }

func check(name string, v, lo, hi float64) error {
	if math.IsNaN(v) || v < lo || v > hi {
		return fmt.Errorf("%s must be between %g and %g", name, lo, hi)
	}
	return nil
}

func Plan(in Input) (Result, error) {
	if err := check("beta", in.Beta, 0.01, 0.99); err != nil {
		return Result{}, err
	}
	if err := check("distance_ly", in.DistanceLy, 0.1, 100); err != nil {
		return Result{}, err
	}
	if err := check("mass_kg", in.MassKg, 1, 100000); err != nil {
		return Result{}, err
	}
	if err := check("launch_year", in.LaunchYear, 2026, 2200); err != nil {
		return Result{}, err
	}
	gamma := Gamma(in.Beta)
	earthYears := in.DistanceLy / in.Beta
	shipYears := earthYears / gamma
	energyTJ := (gamma - 1) * in.MassKg * c * c / 1e12
	verdict := "v_slow"
	if in.Beta >= 0.5 {
		verdict = "v_relativistic"
	} else if in.Beta >= 0.1 {
		verdict = "v_fast"
	}
	rows := make([]Row, 0, len(Destinations))
	for _, d := range Destinations {
		rows = append(rows, Row{
			Label: fmt.Sprintf("%s · %.2f ly", d.Name, d.Ly),
			Value: fmt.Sprintf("%.1f yr", d.Ly/in.Beta/gamma),
		})
	}
	return Result{
		Metrics: map[string]float64{
			"earth_years": round1(earthYears),
			"ship_years":  round1(shipYears),
			"gamma":       math.Round(gamma*1000) / 1000,
			"arrival":     math.Round(in.LaunchYear + earthYears),
			"delay":       round2(in.DistanceLy),
			"energy_tj":   math.Round(energyTJ),
		},
		Verdict: verdict,
		Rows:    rows,
	}, nil
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }
func round2(v float64) float64 { return math.Round(v*100) / 100 }

func Demo() Result {
	r, _ := Plan(DemoInput)
	return r
}
