package main

import (
	"fmt"
	"hash/fnv"
	"math"
	"sort"
	"strings"
)

// Brief is the input: genre/era/restrictions/budget/days for a classic-cinema-inspired project.
type Brief struct {
	Genre        string   `json:"genre"` // noir|western|musical|melodrama|horror|adventure
	Era          string   `json:"era"`   // silent|golden|technicolor|new_wave
	Restrictions []string `json:"restrictions"`
	Budget       float64  `json:"budget"`
	Days         int      `json:"days"`
	Lang         string   `json:"lang,omitempty"` // en|pt|es
}

type Shot struct {
	N           int    `json:"n"`
	ShotType    string `json:"shot_type"`
	Lens        string `json:"lens"`
	Movement    string `json:"movement"`
	Description string `json:"description"`
	DurationSec int    `json:"duration_sec"`
	Day         int    `json:"day"`
}

type DayPlan struct {
	Day      int    `json:"day"`
	Scenes   string `json:"scenes"`
	Location string `json:"location"`
	Call     string `json:"call"`
	Focus    string `json:"focus"`
}

type Prop struct {
	Name    string  `json:"name"`
	Source  string  `json:"source"`
	EstCost float64 `json:"est_cost"`
}

type Risk struct {
	Name       string `json:"name"`
	Level      string `json:"level"` // low|medium|high
	Mitigation string `json:"mitigation"`
}

type BudgetLine struct {
	Category string  `json:"category"`
	Amount   float64 `json:"amount"`
	Pct      float64 `json:"pct"`
}

type Project struct {
	Agent       string       `json:"agent"`
	Date        string       `json:"date"`
	Genre       string       `json:"genre"`
	Era         string       `json:"era"`
	Lang        string       `json:"lang"`
	Titles      []string     `json:"titles"`
	Logline     string       `json:"logline"`
	Storyboard  []Shot       `json:"storyboard"`
	Schedule    []DayPlan    `json:"schedule"`
	Props       []Prop       `json:"props"`
	Risks       []Risk       `json:"risks"`
	BudgetLines []BudgetLine `json:"budget_lines"`
	Budget      float64      `json:"budget"`
	Days        int          `json:"days"`
	TotalShots  int          `json:"total_shots"`
	RuntimeMin  float64      `json:"runtime_min"`
	Feasibility int          `json:"feasibility"`
	Verdict     string       `json:"verdict"` // ready|tight|rethink
}

type tri struct{ en, pt, es string }

func (t tri) get(lang string) string {
	switch lang {
	case "pt":
		return t.pt
	case "es":
		return t.es
	default:
		return t.en
	}
}

type genreDef struct {
	adjectives []string
	nouns      []string
	motif      tri
	props      []tri
	locations  []tri
}

var genres = map[string]genreDef{
	"noir": {
		adjectives: []string{"Midnight", "Velvet", "Ashen", "Crooked", "Silent", "Amber"},
		nouns:      []string{"Alibi", "Staircase", "Confession", "Neon Rain", "Key", "Shadow"},
		motif:      tri{"a stranger with an unsigned letter", "um estranho com uma carta sem assinatura", "un extraño con una carta sin firma"},
		props: []tri{
			{"venetian blinds", "persianas venezianas", "persianas venecianas"},
			{"fedora and trench coat", "chapéu fedora e sobretudo", "sombrero fedora y gabardina"},
			{"rotary telephone", "telefone de disco", "teléfono de disco"},
			{"glass ashtray (prop)", "cinzeiro de vidro (adereço)", "cenicero de vidrio (atrezzo)"},
			{"paper case files", "pastas de papel do caso", "carpetas de papel del caso"},
			{"desk lamp with green shade", "luminária de mesa verde", "lámpara de mesa verde"},
		},
		locations: []tri{
			{"rain-slick alley set", "beco cenográfico molhado de chuva", "callejón escenográfico mojado de lluvia"},
			{"detective office interior", "interior do escritório do detetive", "interior de la oficina del detective"},
			{"hotel corridor", "corredor de hotel", "pasillo de hotel"},
			{"night train compartment", "compartimento de trem noturno", "compartimento de tren nocturno"},
		},
	},
	"western": {
		adjectives: []string{"Dusty", "Last", "Iron", "Golden", "Lonesome", "Scarlet"},
		nouns:      []string{"Horizon", "Stagecoach", "Waterhole", "Marshal", "Canyon", "Promise"},
		motif:      tri{"a rider who owes the town one last favor", "um cavaleiro que deve à cidade um último favor", "un jinete que le debe al pueblo un último favor"},
		props: []tri{
			{"weathered hats and boots", "chapéus e botas gastos", "sombreros y botas gastados"},
			{"wooden crates and barrels", "caixotes e barris de madeira", "cajas y barriles de madera"},
			{"tin cups and enamel plates", "canecas de lata e pratos esmaltados", "tazas de lata y platos esmaltados"},
			{"hand-painted town sign", "placa da cidade pintada à mão", "letrero del pueblo pintado a mano"},
			{"rope, saddle and blanket", "corda, sela e cobertor", "cuerda, silla y manta"},
			{"oil lanterns", "lamparinas a óleo", "faroles de aceite"},
		},
		locations: []tri{
			{"main street facade row", "fileira de fachadas da rua principal", "hilera de fachadas de la calle principal"},
			{"dry creek bed", "leito seco de riacho", "cauce seco de arroyo"},
			{"saloon interior", "interior do saloon", "interior del saloon"},
			{"hilltop at golden hour", "topo da colina na hora dourada", "cima de la colina a la hora dorada"},
		},
	},
	"musical": {
		adjectives: []string{"Tap-Dancing", "Moonlit", "Paper", "Velvet", "Sunny", "Encore"},
		nouns:      []string{"Rehearsal", "Balcony", "Orchestra", "Stairway", "Curtain Call", "Waltz"},
		motif:      tri{"a chorus dancer who hears music in ordinary rooms", "uma dançarina do coro que ouve música em salas comuns", "una bailarina del coro que oye música en salas comunes"},
		props: []tri{
			{"tap shoes and rehearsal skirts", "sapatos de sapateado e saias de ensaio", "zapatos de claqué y faldas de ensayo"},
			{"upright piano", "piano vertical", "piano vertical"},
			{"paper sheet music", "partituras de papel", "partituras de papel"},
			{"stage curtains and ropes", "cortinas de palco e cordas", "telones y cuerdas del escenario"},
			{"umbrella and hat stand", "guarda-chuva e cabideiro", "paraguas y perchero"},
			{"painted backdrop flats", "telões pintados", "telones pintados"},
		},
		locations: []tri{
			{"rehearsal hall with mirrors", "sala de ensaio com espelhos", "sala de ensayo con espejos"},
			{"theatre stage", "palco de teatro", "escenario de teatro"},
			{"rooftop at dusk", "terraço ao entardecer", "azotea al atardecer"},
			{"café terrace", "terraço de café", "terraza de café"},
		},
	},
	"melodrama": {
		adjectives: []string{"Forgotten", "Scarlet", "Winter", "Paper", "Distant", "Tender"},
		nouns:      []string{"Letter", "Garden", "Promise", "Window", "Return", "Vow"},
		motif:      tri{"two siblings divided by an old family house", "dois irmãos divididos por uma antiga casa de família", "dos hermanos divididos por una vieja casa familiar"},
		props: []tri{
			{"sealed letters and ribbon", "cartas seladas e fita", "cartas selladas y cinta"},
			{"porcelain tea set", "jogo de chá de porcelana", "juego de té de porcelana"},
			{"framed family portraits", "retratos de família emoldurados", "retratos familiares enmarcados"},
			{"lace curtains", "cortinas de renda", "cortinas de encaje"},
			{"wooden rocking chair", "cadeira de balanço de madeira", "mecedora de madera"},
			{"garden tools and watering can", "ferramentas de jardim e regador", "herramientas de jardín y regadera"},
		},
		locations: []tri{
			{"family house parlor", "sala da casa de família", "salón de la casa familiar"},
			{"overgrown garden", "jardim tomado pelo mato", "jardín descuidado"},
			{"station platform", "plataforma da estação", "andén de la estación"},
			{"rainy window interior", "interior com janela chuvosa", "interior con ventana lluviosa"},
		},
	},
	"horror": {
		adjectives: []string{"Hollow", "Candlelit", "Buried", "Whispering", "Iron", "Pale"},
		nouns:      []string{"Staircase", "Portrait", "Bell", "Cellar", "Visitor", "Mirror"},
		motif:      tri{"a night caretaker who must never answer the bell twice", "um zelador noturno que nunca deve atender a campainha duas vezes", "un cuidador nocturno que nunca debe responder dos veces a la campana"},
		props: []tri{
			{"candles and brass holders", "velas e castiçais de latão", "velas y candelabros de latón"},
			{"heavy iron keys", "chaves de ferro pesadas", "llaves de hierro pesadas"},
			{"covered mirrors", "espelhos cobertos", "espejos cubiertos"},
			{"creaking wooden chair", "cadeira de madeira rangente", "silla de madera chirriante"},
			{"dusty portrait frames", "molduras de retratos empoeiradas", "marcos de retratos polvorientos"},
			{"hand bell", "campainha de mão", "campana de mano"},
		},
		locations: []tri{
			{"manor staircase", "escadaria do casarão", "escalera de la mansión"},
			{"cellar doorway", "porta do porão", "puerta del sótano"},
			{"candlelit bedroom", "quarto à luz de velas", "dormitorio a la luz de las velas"},
			{"foggy garden gate", "portão do jardim com neblina", "puerta del jardín con niebla"},
		},
	},
	"adventure": {
		adjectives: []string{"Lost", "Golden", "Seven", "Hidden", "Brave", "Emerald"},
		nouns:      []string{"Map", "Compass", "Harbor", "Temple", "Voyage", "Key"},
		motif:      tri{"a mapmaker chasing a coastline that moves", "uma cartógrafa atrás de uma costa que se move", "una cartógrafa tras una costa que se mueve"},
		props: []tri{
			{"rolled maps and compass", "mapas enrolados e bússola", "mapas enrollados y brújula"},
			{"canvas satchels", "bolsas de lona", "bolsas de lona"},
			{"rope ladder", "escada de corda", "escalera de cuerda"},
			{"brass telescope (prop)", "luneta de latão (adereço)", "catalejo de latón (atrezzo)"},
			{"wooden crates with stencils", "caixotes de madeira com estêncil", "cajas de madera con esténcil"},
			{"lanterns and oilcloth coats", "lamparinas e capas enceradas", "faroles y abrigos encerados"},
		},
		locations: []tri{
			{"harbor warehouse", "armazém do porto", "almacén del puerto"},
			{"jungle path set", "trilha de selva cenográfica", "sendero de selva escenográfico"},
			{"ship deck corner", "canto do convés do navio", "rincón de la cubierta del barco"},
			{"ruined archway", "arcada em ruínas", "arcada en ruinas"},
		},
	},
}

var eras = map[string]tri{
	"silent":      {"silent era (1920s)", "era do cinema mudo (anos 1920)", "era del cine mudo (años 1920)"},
	"golden":      {"golden age (1930s–40s)", "era de ouro (anos 1930–40)", "edad de oro (años 1930–40)"},
	"technicolor": {"Technicolor era (1950s)", "era Technicolor (anos 1950)", "era Technicolor (años 1950)"},
	"new_wave":    {"new wave (1960s)", "nouvelle vague (anos 1960)", "nueva ola (años 1960)"},
}

var knownRestrictions = map[string]bool{
	"one_room": true, "single_night": true, "small_cast": true, "black_white": true,
	"practical_effects": true, "no_dialogue": true, "natural_light": true, "handheld": true,
}

var beats = []tri{
	{"Opening frame: the world before %s changes it.", "Quadro de abertura: o mundo antes de %s mudá-lo.", "Cuadro de apertura: el mundo antes de que %s lo cambie."},
	{"First sight of the hero, framed by a doorway.", "Primeira vista do herói, emoldurado por uma porta.", "Primera vista del héroe, enmarcado por una puerta."},
	{"A small object carries the whole secret.", "Um pequeno objeto carrega todo o segredo.", "Un objeto pequeño guarda todo el secreto."},
	{"Two characters meet; neither says what they mean.", "Dois personagens se encontram; nenhum diz o que quer.", "Dos personajes se encuentran; ninguno dice lo que quiere."},
	{"The plan is drawn on paper, in silence.", "O plano é desenhado no papel, em silêncio.", "El plan se dibuja en papel, en silencio."},
	{"A rehearsal / false start that reveals character.", "Um ensaio / falso começo que revela o personagem.", "Un ensayo / falso comienzo que revela al personaje."},
	{"The set piece: the genre shows its signature.", "A cena-assinatura: o gênero mostra sua marca.", "La escena insignia: el género muestra su firma."},
	{"A quiet reversal — the light changes first.", "Uma virada silenciosa — a luz muda primeiro.", "Un giro silencioso: la luz cambia primero."},
	{"Chase, pursuit or race against the clock.", "Perseguição ou corrida contra o relógio.", "Persecución o carrera contra el reloj."},
	{"The confession, held a beat too long.", "A confissão, segurada um instante a mais.", "La confesión, sostenida un instante de más."},
	{"Climax in the signature location.", "Clímax na locação-assinatura.", "Clímax en la locación insignia."},
	{"Final frame echoes the opening — one detail changed.", "Quadro final ecoa a abertura — um detalhe mudou.", "El cuadro final repite la apertura: un detalle cambió."},
}

var extraBeats = []tri{
	{"Alternate coverage of the signature set piece.", "Cobertura alternativa da cena-assinatura.", "Cobertura alternativa de la escena insignia."},
	{"Reaction shots and listening faces.", "Planos de reação e rostos ouvindo.", "Planos de reacción y rostros escuchando."},
	{"Insert: hands, props and the telling detail.", "Insert: mãos, adereços e o detalhe revelador.", "Inserto: manos, atrezzo y el detalle revelador."},
	{"Second angle on the climax for the edit.", "Segundo ângulo do clímax para a montagem.", "Segundo ángulo del clímax para el montaje."},
	{"Empty-set plate before the company moves on.", "Plano do cenário vazio antes da equipe sair.", "Plano del set vacío antes de que el equipo se vaya."},
	{"Tag scene after the final frame — a smile, a door.", "Cena extra após o quadro final — um sorriso, uma porta.", "Escena extra tras el cuadro final: una sonrisa, una puerta."},
}

var shotTypes = []string{"ESTABLISHING", "WIDE", "INSERT", "TWO-SHOT", "OVER-SHOULDER", "MEDIUM", "TRACKING", "CLOSE-UP", "PAN", "CLOSE-UP", "LOW ANGLE", "FINAL FRAME"}
var lenses = []string{"24mm", "32mm", "50mm", "40mm", "50mm", "40mm", "32mm", "85mm", "32mm", "85mm", "24mm", "40mm"}
var movements = []string{"static", "slow dolly-in", "static", "static", "handheld breath", "slow push", "tracking", "static", "pan", "static", "crane down", "static"}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

func normLang(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "pt" || s == "pt-br" {
		return "pt"
	}
	if s == "es" {
		return "es"
	}
	return "en"
}

// rng is a tiny deterministic LCG seeded from the brief.
type rng struct{ s uint64 }

func (r *rng) next(n int) int {
	r.s = r.s*6364136223846793005 + 1442695040888963407
	return int((r.s >> 33) % uint64(n))
}

func seedOf(b Brief) uint64 {
	h := fnv.New64a()
	restr := append([]string(nil), b.Restrictions...)
	sort.Strings(restr)
	fmt.Fprintf(h, "%s|%s|%s|%.2f|%d", b.Genre, b.Era, strings.Join(restr, ","), b.Budget, b.Days)
	return h.Sum64() + 1344
}

func has(b Brief, r string) bool {
	for _, x := range b.Restrictions {
		if x == r {
			return true
		}
	}
	return false
}

func Create(b Brief) (Project, error) {
	b.Genre = strings.ToLower(strings.TrimSpace(b.Genre))
	b.Era = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(b.Era), "-", "_"))
	b.Lang = normLang(b.Lang)
	g, ok := genres[b.Genre]
	if !ok {
		return Project{}, fmt.Errorf("unknown genre %q (noir|western|musical|melodrama|horror|adventure)", b.Genre)
	}
	era, ok := eras[b.Era]
	if !ok {
		return Project{}, fmt.Errorf("unknown era %q (silent|golden|technicolor|new_wave)", b.Era)
	}
	if b.Budget <= 0 || b.Budget > 100000000 {
		return Project{}, fmt.Errorf("budget must be > 0")
	}
	if b.Days < 1 || b.Days > 60 {
		return Project{}, fmt.Errorf("days must be 1..60")
	}
	if len(b.Restrictions) > 8 {
		return Project{}, fmt.Errorf("at most 8 restrictions")
	}
	for i, r := range b.Restrictions {
		r = strings.ToLower(strings.TrimSpace(r))
		if !knownRestrictions[r] {
			return Project{}, fmt.Errorf("unknown restriction %q", r)
		}
		b.Restrictions[i] = r
	}
	r := &rng{s: seedOf(b)}
	lang := b.Lang

	// Titles: 5 distinct deterministic combinations.
	titles := []string{}
	seen := map[string]bool{}
	seenNoun := map[string]bool{}
	for len(titles) < 5 {
		noun := g.nouns[r.next(len(g.nouns))]
		if seenNoun[noun] {
			continue
		}
		seenNoun[noun] = true
		t := "The " + g.adjectives[r.next(len(g.adjectives))] + " " + noun
		if b.Era == "silent" && len(titles) == 0 {
			t = t + " (intertitle edition)"
		}
		if !seen[t] {
			seen[t] = true
			titles = append(titles, t)
		}
	}
	loglineT := tri{
		"In the %s, %s — shot in %d day(s) under classic rules.",
		"Na %s, %s — filmado em %d dia(s) sob regras clássicas.",
		"En la %s, %s — rodado en %d día(s) bajo reglas clásicas.",
	}
	logline := fmt.Sprintf(loglineT.get(lang), era.get(lang), g.motif.get(lang), b.Days)

	// Storyboard: 9..18 shots scaled by days.
	nShots := 9 + b.Days
	if nShots > 18 {
		nShots = 18
	}
	if nShots < 12 {
		nShots = 12
	}
	shots := make([]Shot, 0, nShots)
	runtime := 0
	for i := 0; i < nShots; i++ {
		beat := beats[i%len(beats)]
		if i >= len(beats) {
			beat = extraBeats[(i-len(beats))%len(extraBeats)]
		}
		desc := beat.get(lang)
		if strings.Contains(desc, "%s") {
			desc = fmt.Sprintf(desc, g.motif.get(lang))
		}
		dur := 25 + r.next(70)
		if b.Era == "silent" {
			dur += 15
		}
		runtime += dur
		mv := movements[i%len(movements)]
		if has(b, "handheld") && i%3 == 1 {
			mv = "handheld"
		}
		shots = append(shots, Shot{
			N: i + 1, ShotType: shotTypes[i%len(shotTypes)], Lens: lenses[i%len(lenses)],
			Movement: mv, Description: desc, DurationSec: dur,
			Day: 1 + (i*b.Days)/nShots,
		})
	}

	// Schedule: one plan per day, shots distributed in order.
	focus := []tri{
		{"establishing + hero introduction", "planos de abertura + apresentação do herói", "apertura + presentación del héroe"},
		{"dialogue / performance coverage", "cobertura de diálogo / atuação", "cobertura de diálogo / actuación"},
		{"signature set piece", "cena-assinatura", "escena insignia"},
		{"inserts, props and pickups", "inserts, adereços e planos de apoio", "insertos, atrezzo y planos de apoyo"},
		{"climax + final frame", "clímax + quadro final", "clímax + cuadro final"},
	}
	schedule := make([]DayPlan, 0, b.Days)
	for d := 1; d <= b.Days; d++ {
		var nums []string
		for _, s := range shots {
			if s.Day == d {
				nums = append(nums, fmt.Sprint(s.N))
			}
		}
		if len(nums) == 0 {
			nums = []string{"pickups"}
		}
		loc := g.locations[(d-1)%len(g.locations)].get(lang)
		if has(b, "one_room") {
			loc = g.locations[1%len(g.locations)].get(lang)
		}
		call := "07:00"
		if has(b, "single_night") || b.Genre == "noir" || b.Genre == "horror" {
			call = "18:00"
		}
		schedule = append(schedule, DayPlan{Day: d, Scenes: strings.Join(nums, ", "), Location: loc, Call: call,
			Focus: focus[(d-1)*len(focus)/b.Days].get(lang)})
	}

	// Props: genre pool (rotated by seed) + restriction extras, cost scaled to budget.
	sources := []tri{
		{"rental house", "locadora de adereços", "alquiler de atrezzo"},
		{"thrift / second-hand", "brechó / segunda mão", "segunda mano"},
		{"build in workshop", "construir na oficina", "construir en taller"},
		{"borrow from theatre", "emprestar do teatro", "prestar del teatro"},
	}
	props := []Prop{}
	start := r.next(len(g.props))
	for i := 0; i < len(g.props); i++ {
		p := g.props[(start+i)%len(g.props)]
		props = append(props, Prop{Name: p.get(lang), Source: sources[(start+i)%len(sources)].get(lang),
			EstCost: round2(b.Budget * (0.004 + 0.002*float64((start+i)%4)))})
	}
	if has(b, "practical_effects") {
		props = append(props, Prop{Name: tri{"practical effects kit (fans, haze, breakaway)", "kit de efeitos práticos (ventiladores, fumaça, quebraveis)", "kit de efectos prácticos (ventiladores, humo, rompibles)"}.get(lang),
			Source: sources[2].get(lang), EstCost: round2(b.Budget * 0.02)})
	}
	if b.Era == "silent" {
		props = append(props, Prop{Name: tri{"hand-lettered intertitle cards", "cartelas desenhadas à mão", "carteles escritos a mano"}.get(lang),
			Source: sources[2].get(lang), EstCost: round2(b.Budget * 0.006)})
	}

	// Budget breakdown: weights adjusted by restrictions/era, normalized to the budget.
	weights := map[string]float64{"cast": 28, "crew": 26, "locations": 14, "props_costume": 12, "stock_post": 12, "contingency": 8}
	if has(b, "small_cast") {
		weights["cast"] -= 10
		weights["contingency"] += 4
		weights["props_costume"] += 6
	}
	if has(b, "one_room") {
		weights["locations"] -= 9
		weights["props_costume"] += 5
		weights["crew"] += 4
	}
	if has(b, "practical_effects") {
		weights["props_costume"] += 7
		weights["stock_post"] -= 4
		weights["contingency"] -= 3
	}
	if has(b, "black_white") || b.Era == "silent" {
		weights["stock_post"] -= 4
		weights["locations"] += 4
	}
	if b.Era == "technicolor" {
		weights["props_costume"] += 5
		weights["stock_post"] += 3
		weights["cast"] -= 8
	}
	if has(b, "natural_light") {
		weights["crew"] -= 5
		weights["contingency"] += 5
	}
	order := []string{"cast", "crew", "locations", "props_costume", "stock_post", "contingency"}
	totalW := 0.0
	for _, c := range order {
		if weights[c] < 2 {
			weights[c] = 2
		}
		totalW += weights[c]
	}
	lines := []BudgetLine{}
	acc := 0.0
	for i, c := range order {
		amt := round2(b.Budget * weights[c] / totalW)
		if i == len(order)-1 {
			amt = round2(b.Budget - acc)
		}
		acc += amt
		lines = append(lines, BudgetLine{Category: c, Amount: amt, Pct: round2(100 * amt / b.Budget)})
	}

	// Risks: conditional, honest.
	risks := []Risk{}
	add := func(name, level, mit tri) {
		risks = append(risks, Risk{Name: name.get(lang), Level: level.en, Mitigation: mit.get(lang)})
	}
	perDay := b.Budget / float64(b.Days)
	if perDay < 1500 {
		add(tri{"thin daily budget", "orçamento diário apertado", "presupuesto diario ajustado"},
			tri{"high", "high", "high"},
			tri{"cut locations, borrow props, protect contingency", "corte locações, empreste adereços, proteja a reserva", "recorta locaciones, presta atrezzo, protege la reserva"})
	}
	if float64(nShots)/float64(b.Days) > 4 {
		add(tri{"too many setups per day", "planos demais por dia", "demasiados planos por día"},
			tri{"medium", "medium", "medium"},
			tri{"pre-light the signature set; shoot inserts last", "pré-ilumine o cenário-assinatura; inserts por último", "preilumina el set insignia; insertos al final"})
	}
	if has(b, "single_night") {
		add(tri{"single-night continuity", "continuidade de uma só noite", "continuidad de una sola noche"},
			tri{"medium", "medium", "medium"},
			tri{"continuity photos every setup; same haze level", "fotos de continuidade a cada plano; mesma fumaça", "fotos de continuidad en cada plano; mismo humo"})
	}
	if has(b, "no_dialogue") || b.Era == "silent" {
		add(tri{"story must read without dialogue", "história precisa ler sem diálogo", "la historia debe leerse sin diálogo"},
			tri{"medium", "medium", "medium"},
			tri{"test the storyboard mute on a friend before day 1", "teste o storyboard mudo com um amigo antes do dia 1", "prueba el storyboard mudo con un amigo antes del día 1"})
	}
	if has(b, "natural_light") {
		add(tri{"weather / golden-hour window", "clima / janela da hora dourada", "clima / ventana de la hora dorada"},
			tri{"medium", "medium", "medium"},
			tri{"schedule exteriors first, interiors as cover set", "exteriores primeiro, interiores como cobertura", "exteriores primero, interiores como cobertura"})
	}
	add(tri{"period detail anachronisms", "anacronismos de época", "anacronismos de época"},
		tri{"low", "low", "low"},
		tri{"one person owns the anachronism checklist on set", "uma pessoa cuida da lista de anacronismos no set", "una persona cuida la lista de anacronismos en el set"})
	add(tri{"rights: classic inspiration is not a license", "direitos: inspiração clássica não é licença", "derechos: la inspiración clásica no es una licencia"},
		tri{"low", "low", "low"},
		tri{"original script/characters; check any quoted material", "roteiro/personagens originais; confira citações", "guion/personajes originales; revisa las citas"})

	// Feasibility score.
	score := 86
	if perDay < 800 {
		score -= 26
	} else if perDay < 1500 {
		score -= 14
	} else if perDay < 4000 {
		score -= 5
	}
	score -= 3 * len(b.Restrictions)
	if float64(nShots)/float64(b.Days) > 4 {
		score -= 10
	}
	if b.Days == 1 {
		score -= 8
	}
	if has(b, "one_room") {
		score += 6
	}
	if has(b, "small_cast") {
		score += 4
	}
	if score > 98 {
		score = 98
	}
	if score < 5 {
		score = 5
	}
	verdict := "ready"
	if score < 55 {
		verdict = "rethink"
	} else if score < 75 {
		verdict = "tight"
	}

	return Project{
		Agent: "ara1344", Date: "2026-12-17", Genre: b.Genre, Era: b.Era, Lang: lang,
		Titles: titles, Logline: logline, Storyboard: shots, Schedule: schedule,
		Props: props, Risks: risks, BudgetLines: lines, Budget: round2(b.Budget), Days: b.Days,
		TotalShots: nShots, RuntimeMin: round2(float64(runtime) / 60),
		Feasibility: score, Verdict: verdict,
	}, nil
}

func DemoBrief() Brief {
	return Brief{Genre: "noir", Era: "golden", Restrictions: []string{"one_room", "black_white", "small_cast"},
		Budget: 18000, Days: 6, Lang: "en"}
}
