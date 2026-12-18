// ARA 2004 — Warehouse Robot Fleet Board. Local-first, standard library only.
package main

import (
	"errors"
	"math"
)

type Input struct {
	Robots float64 `json:"robots"`
	TasksHour float64 `json:"tasks_hour"`
	Aisles float64 `json:"aisles"`
	AvgTripMin float64 `json:"avg_trip_min"`
	Chargers float64 `json:"chargers"`
	BatteryHours float64 `json:"battery_hours"`
	CongestionPct float64 `json:"congestion_pct"`
}

type Metric struct {
	Key   string  `json:"key"`
	Value float64 `json:"value"`
	Unit  string  `json:"unit"`
}

type Result struct {
	Metrics  []Metric `json:"metrics"`
	Warnings []string `json:"warnings"`
	Verdict  string   `json:"verdict"`
}

func clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }
func round2(v float64) float64       { return math.Round(v*100) / 100 }

func demoInput() Input { return Input{Robots: 12, TasksHour: 68, Aisles: 8, AvgTripMin: 6, Chargers: 3, BatteryHours: 5, CongestionPct: 20} }

func compute(in Input) (Result, error) {
	if in.Robots <= 0 || in.TasksHour <= 0 || in.AvgTripMin <= 0 {
		return Result{}, errors.New("robots, tasks_hour and avg_trip_min must be positive")
	}
	chargeShare := 0.75 / (in.BatteryHours + 0.75)
	effective := in.Robots * (1 - chargeShare) * (1 - in.CongestionPct/100*0.6)
	capacity := effective * 60 / in.AvgTripMin
	util := in.TasksHour / capacity * 100
	queue := math.Max(0, (util-70)/6) + in.CongestionPct/12
	chargersNeeded := math.Ceil(in.Robots * chargeShare * 1.15)
	throughput := math.Min(in.TasksHour, capacity) * 16
	idle := math.Max(0, effective-in.TasksHour*in.AvgTripMin/60)
	w := []string{}
	if in.CongestionPct >= 35 { w = append(w, "congestion") }
	if in.Chargers < chargersNeeded { w = append(w, "chargers") }
	if util > 85 { w = append(w, "utilization") }
	verdict := "smooth"
	if util > 100 { verdict = "bottleneck" } else if util > 75 { verdict = "busy" }
	return Result{Metrics: []Metric{
		{"capacity_hour", round2(capacity), ""}, {"utilization_pct", round2(util), "%"},
		{"queue_min", round2(queue), "min"}, {"chargers_needed", round2(chargersNeeded), ""},
		{"throughput_day", round2(throughput), ""}, {"idle_robots", round2(idle), ""},
	}, Warnings: w, Verdict: verdict}, nil
}
