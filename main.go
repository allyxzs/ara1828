package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func demoText() string {
	r := Plan(demoInput())
	return fmt.Sprintf("ARA 1828 — Beach Trip Planner (demo, 2026-12-18)\n"+
		"3 people · 24 km by car · 10h-16h · peak UV 8\n"+
		"total %.2f · travel %.0f min · beach %.0f h · water %.1f L · umbrellas %.0f",
		r.Stats["total"], r.Stats["travel_min"], r.Stats["beach_hours"],
		r.Stats["water_l"], r.Stats["umbrellas"])
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: ara1828 demo | plan <file.json> | grafico [path] | serve | --version")
		os.Exit(2)
	}
	switch args[0] {
	case "demo":
		fmt.Println(demoText())
	case "--version", "version":
		fmt.Println("ara1828 1.0.0")
	case "grafico":
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(GraficoSVG()), 0o644); err != nil {
				panic(err)
			}
		} else {
			fmt.Print(GraficoSVG())
		}
	case "plan":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1828 plan <file.json>")
			os.Exit(2)
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			panic(err)
		}
		in := demoInput()
		if err := json.Unmarshal(data, &in); err != nil {
			panic(err)
		}
		out, _ := json.Marshal(Plan(in))
		fmt.Println(string(out))
	case "serve":
		if err := serve(); err != nil {
			panic(err)
		}
	default:
		fmt.Fprintln(os.Stderr, "usage: ara1828 demo | plan <file.json> | grafico [path] | serve | --version")
		os.Exit(2)
	}
}
