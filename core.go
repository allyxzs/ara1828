package main

import (
	"fmt"
	"math"
)

// Input is a beach day plan.
type Input struct {
	People        float64 `json:"people"`
	DistanceKm    float64 `json:"distance_km"`
	Mode          string  `json:"mode"`
	UVIndex       float64 `json:"uv_index"`
	ArrivalHour   float64 `json:"arrival_hour"`
	DepartureHour float64 `json:"departure_hour"`
	UmbrellaPrice float64 `json:"umbrella_price"`
	ParkingPrice  float64 `json:"parking_price"`
}

func demoInput() Input {
	return Input{People: 3, DistanceKm: 24, Mode: "car", UVIndex: 8,
		ArrivalHour: 10, DepartureHour: 16, UmbrellaPrice: 15, ParkingPrice: 12}
}

// Result is the JSON shape shared by CLI and API.
type Result struct {
	Stats    map[string]float64 `json:"stats"`
	Verdict  string             `json:"verdict"`
	Warnings []string           `json:"warnings"`
	Rows     [][]any            `json:"rows"`
}

func round2(x float64) float64 { return math.Round(x*100) / 100 }

// UVAt models the hourly UV bell curve peaking at 13h.
func UVAt(peak float64, hour int) float64 {
	d := float64(hour) - 13
	return round2(peak * math.Exp(-(d*d)/8))
}

func uvVerdict(peak float64) string {
	switch {
	case peak < 3:
		return "uv_low"
	case peak < 6:
		return "uv_moderate"
	case peak < 8:
		return "uv_high"
	default:
		return "uv_very_high"
	}
}

func Plan(in Input) Result {
	people := math.Max(in.People, 1)
	km := math.Max(in.DistanceKm, 0)
	var travelCost, travelMin float64
	switch in.Mode {
	case "bus":
		travelCost = 4.5 * people * 2
		travelMin = km/25*60 + 15
	case "bike":
		travelCost = 0
		travelMin = km / 15 * 60
	default: // car
		travelCost = km*0.55*2 + in.ParkingPrice
		travelMin = km / 45 * 60
	}
	beachHours := math.Max(in.DepartureHour-in.ArrivalHour, 0)
	umbrellas := math.Ceil(people / 3)
	shadeCost := umbrellas * in.UmbrellaPrice
	total := round2(travelCost + shadeCost)
	warnings := []string{}
	if in.UVIndex >= 8 {
		warnings = append(warnings, "uv_high")
	}
	if in.Mode == "car" && travelMin > 90 {
		warnings = append(warnings, "long_drive")
	}
	if beachHours < 2 {
		warnings = append(warnings, "short_stay")
	}
	if in.Mode == "bike" && km > 20 {
		warnings = append(warnings, "bike_far")
	}
	rows := [][]any{{"travel", round2(travelCost)}, {"shade", round2(shadeCost)}}
	for h := 8; h <= 18; h++ {
		rows = append(rows, []any{fmt.Sprintf("UV %dh", h), UVAt(in.UVIndex, h)})
	}
	return Result{
		Stats: map[string]float64{
			"total": total, "travel_min": round2(travelMin),
			"beach_hours": round2(beachHours), "water_l": round2(0.5 * beachHours * people),
			"sunscreen": math.Ceil(beachHours / 2), "umbrellas": umbrellas,
		},
		Verdict:  uvVerdict(in.UVIndex),
		Warnings: warnings,
		Rows:     rows,
	}
}
