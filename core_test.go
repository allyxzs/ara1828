package main

import "testing"

func TestDemoTotals(t *testing.T) {
	r := Plan(demoInput())
	if r.Stats["total"] != 53.40 || r.Stats["water_l"] != 9 || r.Stats["umbrellas"] != 1 {
		t.Fatalf("demo stats: %+v", r.Stats)
	}
	if r.Stats["beach_hours"] != 6 || r.Stats["sunscreen"] != 3 {
		t.Fatalf("hours/sunscreen: %+v", r.Stats)
	}
	if r.Verdict != "uv_very_high" {
		t.Fatalf("verdict %s", r.Verdict)
	}
}

func TestModesAndUV(t *testing.T) {
	in := demoInput()
	in.Mode = "bus"
	if got := Plan(in).Stats["total"]; got != 42 { // 4.5*3*2 + 15 shade
		t.Fatalf("bus total %v", got)
	}
	in.Mode = "bike"
	in.DistanceKm = 30
	found := false
	for _, w := range Plan(in).Warnings {
		if w == "bike_far" {
			found = true
		}
	}
	if !found {
		t.Fatal("bike_far warning missing")
	}
	if UVAt(8, 13) != 8 || UVAt(8, 8) >= UVAt(8, 11) {
		t.Fatalf("uv curve %v %v", UVAt(8, 8), UVAt(8, 11))
	}
	if uvVerdict(2) != "uv_low" || uvVerdict(7) != "uv_high" {
		t.Fatal("uv verdicts")
	}
}

func TestGraficoDeterministic(t *testing.T) {
	if GraficoSVG() != GraficoSVG() {
		t.Fatal("grafico not deterministic")
	}
}
