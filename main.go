package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func printProject(p Project) {
	titles := map[string]string{
		"en": "ARA 1344 — Classic Cinema Atelier (demo, 2026-12-17)",
		"pt": "ARA 1344 — Ateliê de Cinema Clássico (demo, 2026-12-17)",
		"es": "ARA 1344 — Taller de Cine Clásico (demo, 2026-12-17)",
	}
	fmt.Println(titles[p.Lang])
	fmt.Printf("%s · %s · budget %.2f · %d day(s) · %d shots · ~%.1f min · feasibility %d/100 (%s)\n",
		p.Genre, p.Era, p.Budget, p.Days, p.TotalShots, p.RuntimeMin, p.Feasibility, p.Verdict)
	fmt.Println(p.Logline)
	for i, t := range p.Titles {
		fmt.Printf("  title %d: %s\n", i+1, t)
	}
	for _, s := range p.Storyboard {
		fmt.Printf("  #%02d day %d %-13s %s %-14s %3ds  %s\n", s.N, s.Day, s.ShotType, s.Lens, s.Movement, s.DurationSec, s.Description)
	}
	for _, d := range p.Schedule {
		fmt.Printf("  day %d call %s shots %s @ %s — %s\n", d.Day, d.Call, d.Scenes, d.Location, d.Focus)
	}
	for _, l := range p.BudgetLines {
		fmt.Printf("  budget %-14s %9.2f  %.1f%%\n", l.Category, l.Amount, l.Pct)
	}
	for _, r := range p.Risks {
		fmt.Printf("  risk [%s] %s — %s\n", r.Level, r.Name, r.Mitigation)
	}
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) {
			return normLang(args[i+1])
		}
	}
	return "en"
}

func main() {
	args := os.Args[1:]
	lang := langArg(args)
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1344 1.0.0")
	case "demo":
		b := DemoBrief()
		b.Lang = lang
		p, err := Create(b)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printProject(p)
	case "project", "criar", "proyecto":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1344 project exemplo/projeto.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var b Brief
		if err := json.Unmarshal(raw, &b); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if b.Lang == "" {
			b.Lang = lang
		}
		p, err := Create(b)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printProject(p)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		p, err := Create(DemoBrief())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if err := os.WriteFile(out, []byte(ChartSVG(p)), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | project <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
