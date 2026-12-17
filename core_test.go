package main

import (
	"math"
	"os"
	"strings"
	"testing"
)

func TestCreateDemo(t *testing.T) {
	p, err := Create(DemoBrief())
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Titles) != 5 || p.TotalShots != 15 || len(p.Storyboard) != 15 || len(p.Schedule) != 6 {
		t.Fatalf("titles/shots/schedule: %+v", p)
	}
	if p.Feasibility < 5 || p.Feasibility > 98 || p.Verdict == "" || len(p.Props) == 0 || len(p.Risks) == 0 {
		t.Fatalf("score/props/risks: %+v", p)
	}
	seen := map[string]bool{}
	for _, title := range p.Titles {
		if seen[title] {
			t.Fatal("duplicate title")
		}
		seen[title] = true
	}
}

func TestDeterministic(t *testing.T) {
	a, _ := Create(DemoBrief())
	b, _ := Create(DemoBrief())
	if a.Titles[0] != b.Titles[0] || a.Storyboard[3].Description != b.Storyboard[3].Description ||
		a.Feasibility != b.Feasibility || a.BudgetLines[0].Amount != b.BudgetLines[0].Amount {
		t.Fatal("not deterministic")
	}
	other := DemoBrief()
	other.Genre = "western"
	c, _ := Create(other)
	if c.Titles[0] == a.Titles[0] && c.Logline == a.Logline {
		t.Fatal("genre should change project")
	}
}

func TestBudgetSumsToTotal(t *testing.T) {
	for _, brief := range []Brief{
		DemoBrief(),
		{Genre: "musical", Era: "technicolor", Budget: 50000, Days: 12, Restrictions: []string{"practical_effects"}},
		{Genre: "horror", Era: "silent", Budget: 900, Days: 2, Restrictions: []string{"no_dialogue", "single_night"}},
	} {
		p, err := Create(brief)
		if err != nil {
			t.Fatal(err)
		}
		sum := 0.0
		for _, l := range p.BudgetLines {
			sum += l.Amount
		}
		if math.Abs(sum-brief.Budget) > 0.01 {
			t.Errorf("budget sum %.2f != %.2f", sum, brief.Budget)
		}
		if len(p.BudgetLines) != 6 {
			t.Fatal("want 6 budget lines")
		}
	}
}

func TestRestrictionsShapeProject(t *testing.T) {
	base := Brief{Genre: "noir", Era: "golden", Budget: 20000, Days: 5}
	one := base
	one.Restrictions = []string{"one_room", "small_cast"}
	pb, _ := Create(base)
	po, _ := Create(one)
	loc := func(p Project) float64 {
		for _, l := range p.BudgetLines {
			if l.Category == "locations" {
				return l.Pct
			}
		}
		return 0
	}
	if loc(po) >= loc(pb) {
		t.Fatal("one_room should cut location share")
	}
	for _, d := range po.Schedule {
		if d.Location != po.Schedule[0].Location {
			t.Fatal("one_room schedule should reuse one location")
		}
	}
}

func TestValidation(t *testing.T) {
	bad := []Brief{
		{Genre: "cyberpunk", Era: "golden", Budget: 1000, Days: 3},
		{Genre: "noir", Era: "future", Budget: 1000, Days: 3},
		{Genre: "noir", Era: "golden", Budget: 0, Days: 3},
		{Genre: "noir", Era: "golden", Budget: 1000, Days: 0},
		{Genre: "noir", Era: "golden", Budget: 1000, Days: 61},
		{Genre: "noir", Era: "golden", Budget: 1000, Days: 3, Restrictions: []string{"underwater"}},
	}
	for _, b := range bad {
		if _, err := Create(b); err == nil {
			t.Errorf("should fail: %+v", b)
		}
	}
}

func TestTrilingualOutput(t *testing.T) {
	outs := map[string]Project{}
	for _, lang := range []string{"en", "pt", "es"} {
		b := DemoBrief()
		b.Lang = lang
		p, err := Create(b)
		if err != nil || p.Lang != lang {
			t.Fatalf("%s: %+v %v", lang, p.Lang, err)
		}
		outs[lang] = p
	}
	if outs["en"].Logline == outs["pt"].Logline || outs["pt"].Logline == outs["es"].Logline {
		t.Fatal("loglines should differ by language")
	}
	if outs["en"].Storyboard[1].Description == outs["es"].Storyboard[1].Description {
		t.Fatal("storyboard descriptions should be localized")
	}
}

func TestChartDeterministic(t *testing.T) {
	p, _ := Create(DemoBrief())
	a, b := ChartSVG(p), ChartSVG(p)
	if a != b || !strings.Contains(a, "ARA 1344") || !strings.Contains(a, "Props") {
		t.Fatal("chart")
	}
}

func TestTrilingualPage(t *testing.T) {
	for _, needle := range []string{"en:{", "pt:{", "es:{", "localStorage", "ara1344-lang", `data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "document.documentElement.lang"} {
		if !strings.Contains(pageHTML, needle) {
			t.Errorf("page missing %s", needle)
		}
	}
	for _, key := range []string{"title", "subtitle", "brief", "storyboard", "schedule", "props", "risks", "limits", "create", "g_noir", "r_one_room", "c_cast", "v_ready"} {
		if n := strings.Count(pageHTML, "{"+key+":\"") + strings.Count(pageHTML, ","+key+":\""); n != 3 {
			t.Errorf("key %s appears %d times, want 3", key, n)
		}
	}
}

func TestReadmesTrilingual(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif", "assets/print.png", "assets/grafico.svg", "13440"} {
			if !strings.Contains(string(raw), link) {
				t.Errorf("%s missing %s", f, link)
			}
		}
	}
}
