package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"log"
	"math/rand"
	"sort"
	"time"
	_ "time/tzdata" // fuseaux horaires embarqués (image Docker scratch)
)

//go:embed data
var dataFS embed.FS

type Star struct {
	ID        int      `json:"id"`
	Slug      string   `json:"slug"`
	Name      string   `json:"name"`
	Category  string   `json:"category"`
	Genre     string   `json:"genre"`
	Bio       string   `json:"bio"`
	Members   []string `json:"members"`
	DebutYear int      `json:"debut_year"`
	Aura      int64    `json:"aura"`
	Followers int64    `json:"followers"`
	Growth    int64    `json:"growth"`
	Emoji     string   `json:"emoji"`
	Hidden    bool     `json:"hidden"`
}

type Venue struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	City        string  `json:"city"`
	Country     string  `json:"country"`
	CountryCode string  `json:"country_code"`
	Lat         float64 `json:"lat"`
	Lon         float64 `json:"lon"`
	Capacity    int     `json:"capacity"`
}

type Event struct {
	ID            int
	StarID        int
	VenueID       int
	Type          string
	Title         string
	StartsAt      time.Time
	PreviousDates []time.Time
	Cancelled     bool
	CancelReason  string
	PriceEUR      float64
	SoldOut       bool
}

type DB struct {
	stars     []Star
	starByID  map[int]*Star
	venues    []Venue
	venueByID map[int]*Venue
	events    []Event
	eventByID map[int]*Event
	anchor    time.Time
}

func loadJSON(name string, v any) {
	raw, err := dataFS.ReadFile("data/" + name)
	if err != nil {
		log.Fatalf("lecture %s : %v", name, err)
	}
	if err := json.Unmarshal(raw, v); err != nil {
		log.Fatalf("décodage %s : %v", name, err)
	}
}

func loadDB(seed string, anchor time.Time) *DB {
	db := &DB{starByID: map[int]*Star{}, venueByID: map[int]*Venue{}, eventByID: map[int]*Event{}, anchor: anchor}
	loadJSON("stars.json", &db.stars)
	loadJSON("venues.json", &db.venues)
	for i := range db.stars {
		db.starByID[db.stars[i].ID] = &db.stars[i]
	}
	for i := range db.venues {
		db.venueByID[db.venues[i].ID] = &db.venues[i]
	}
	db.events = generateEvents(db, seed, anchor)
	sort.SliceStable(db.events, func(i, j int) bool { return db.events[i].StartsAt.Before(db.events[j].StartsAt) })
	for i := range db.events {
		db.events[i].ID = i + 1
		db.eventByID[i+1] = &db.events[i]
	}
	return db
}

// ---------- Génération des événements ----------

func rngFor(seed string, starID int) *rand.Rand {
	h := fnv.New64a()
	fmt.Fprintf(h, "%s/%d", seed, starID)
	return rand.New(rand.NewSource(int64(h.Sum64())))
}

func pick[T any](r *rand.Rand, list []T) T { return list[r.Intn(len(list))] }

var typesByCategory = map[string][]string{
	"musique":   {"concert", "concert", "festival", "showcase"},
	"sport":     {"match", "match", "tournoi", "entrainement-public"},
	"stream":    {"live", "live", "tournoi", "meetup"},
	"influence": {"meetup", "dedicace", "live"},
	"cuisine":   {"atelier", "live", "dedicace"},
	"tech":      {"conference", "meetup", "live"},
	"humour":    {"spectacle", "spectacle", "festival"},
	"secret":    {"meetup"},
}

var tourNames = []string{"Aura Tour", "Mode Avion Tour", "En Sah Tour", "Main Character Tour", "Flemme Tour",
	"Rizz Tour", "Délulu Tour", "Sans Wifi Tour", "Chill Tour", "Retour de Bâton Tour", "Plus Jamais Tour", "Tour Final (encore)"}
var opponents = []string{"AS Pyjama", "Les Mollets d'Acier", "Real Madrid de Laval", "Olympique de la Sieste",
	"Les Pieds Carrés", "Dynamo Tartiflette", "FC Retard", "Les Genoux en Mousse"}
var festivals = []string{"Festival des Vieilles Charrues… à roulettes", "Hype Fest", "Festival du Brainrot",
	"Rock en Sieste", "Les Nuits de la Flemme", "Festival Main Character"}
var cancelReasons = []string{
	"Le Wi-Fi de la salle est tombé.",
	"L'artiste a raté son réveil (quatre fois).",
	"Grève des pigeons de la place.",
	"La star attendait encore la sortie de GTA VI.",
	"Le chat de l'artiste s'est assis sur le clavier.",
	"Billetterie vendue en NFT, personne n'a compris.",
	"Le cochonnet a disparu.",
	"Alerte météo : averse de memes.",
}

func titleFor(r *rand.Rand, s *Star, typ string) string {
	switch typ {
	case "concert":
		return fmt.Sprintf("%s — %s", s.Name, pick(r, tourNames))
	case "festival":
		return fmt.Sprintf("%s au %s", s.Name, pick(r, festivals))
	case "showcase":
		return fmt.Sprintf("Showcase surprise de %s", s.Name)
	case "match":
		return fmt.Sprintf("%s vs %s", s.Name, pick(r, opponents))
	case "tournoi":
		return fmt.Sprintf("Tournoi « %s » avec %s", pick(r, []string{"Coupe de la Flemme", "Hype Cup", "Trophée du Canapé", "Grand Prix de l'Aura"}), s.Name)
	case "entrainement-public":
		return fmt.Sprintf("Entraînement ouvert au public de %s", s.Name)
	case "live":
		return fmt.Sprintf("Live IRL : %s %s", s.Name, pick(r, []string{"lit les commentaires", "réagit à vos memes", "tente un record", "répond à tout", "ne dort pas pendant 24 h"}))
	case "meetup":
		return fmt.Sprintf("Rencontre avec %s", s.Name)
	case "dedicace":
		return fmt.Sprintf("Séance de dédicaces de %s", s.Name)
	case "atelier":
		return fmt.Sprintf("Atelier cuisine : %s", pick(r, []string{"les pâtes en 3 minutes", "le croque-monsieur ultime", "la soupe au micro-ondes", "l'œuf parfait (ou presque)"}))
	case "conference":
		return fmt.Sprintf("Conférence de %s : %s", s.Name, pick(r, []string{"l'avenir, c'est maintenant", "pourquoi tout va bien", "les 10 erreurs à éviter (la 7 va vous surprendre)", "comment survivre à 2038"}))
	case "spectacle":
		return fmt.Sprintf("%s — spectacle « %s »", s.Name, pick(r, []string{"En sah", "Wesh Alors", "Le Vocal de 8 Minutes", "Rien à voir"}))
	}
	return s.Name
}

func priceFor(r *rand.Rand, typ string) float64 {
	if typ == "entrainement-public" || typ == "dedicace" || r.Float64() < 0.15 {
		return 0
	}
	return float64(5+r.Intn(146)) - 0.01
}

func generateEvents(db *DB, seed string, anchor time.Time) []Event {
	var events []Event
	regular := []int{}
	for _, v := range db.venues {
		if v.Capacity > 10 {
			regular = append(regular, v.ID)
		}
	}
	hours := []int{14, 16, 18, 19, 20, 20, 21, 21, 22}
	loc, _ := time.LoadLocation("Europe/Paris")

	for i := range db.stars {
		s := &db.stars[i]
		if s.Hidden {
			continue
		}
		r := rngFor(seed, s.ID)
		n := 3 + r.Intn(7)
		types := typesByCategory[s.Category]
		for k := 0; k < n; k++ {
			typ := pick(r, types)
			day := anchor.AddDate(0, 0, r.Intn(900)-540)
			start := time.Date(day.Year(), day.Month(), day.Day(), pick(r, hours), pick(r, []int{0, 0, 30}), 0, 0, loc).UTC()
			e := Event{
				StarID:   s.ID,
				VenueID:  pick(r, regular),
				Type:     typ,
				Title:    titleFor(r, s, typ),
				StartsAt: start,
				PriceEUR: priceFor(r, typ),
			}
			switch x := r.Float64(); {
			case x < 0.06:
				e.Cancelled = true
				e.CancelReason = pick(r, cancelReasons)
			case x < 0.14:
				for p := 1 + r.Intn(3); p > 0; p-- {
					e.PreviousDates = append(e.PreviousDates, start.AddDate(0, -p*(1+r.Intn(3)), 0))
				}
			}
			if r.Float64() < 0.03 {
				e.VenueID = 34 // Null Island : coordonnées 0,0, le classique bug de géocodage
			}
			e.SoldOut = r.Float64() < 0.2
			events = append(events, e)
		}
	}
	return append(events, fixedEvents()...)
}

// fixedEvents : événements à date fixe (actualité et easter eggs).
func fixedEvents() []Event {
	paris, _ := time.LoadLocation("Europe/Paris")
	d := func(y int, m time.Month, day, h, min int, loc *time.Location) time.Time {
		return time.Date(y, m, day, h, min, 0, 0, loc).UTC()
	}
	ny, _ := time.LoadLocation("America/New_York")
	return []Event{
		{StarID: 19, VenueID: 22, Type: "live", Title: "GTAttente — nuit de lancement de GTA VI (enfin)",
			StartsAt: d(2026, 11, 19, 0, 0, ny), PriceEUR: 0,
			PreviousDates: []time.Time{d(2025, 10, 15, 0, 0, ny), d(2026, 5, 26, 0, 0, ny)}},
		{StarID: 19, VenueID: 3, Type: "live", Title: "GTAttente — Jour 1 sans rien attendre : la crise existentielle en direct",
			StartsAt: d(2026, 11, 20, 20, 0, paris), PriceEUR: 0},
		{StarID: 8, VenueID: 3, Type: "concert", Title: "Le Grand Reset — nuit du 31 décembre, retour aux memes de 2016",
			StartsAt: d(2025, 12, 31, 23, 30, paris), PriceEUR: 20.16},
		{StarID: 33, VenueID: 34, Type: "conference", Title: "Le Bug de 2038 — la fin du monde (en 32 bits)",
			StartsAt: time.Date(2038, 1, 19, 3, 14, 7, 0, time.UTC), PriceEUR: 21.47},
		{StarID: 67, VenueID: 18, Type: "concert", Title: "Six-Sept — concert du 6/7",
			StartsAt: d(2026, 7, 6, 21, 0, paris), PriceEUR: 6.7},
		{StarID: 67, VenueID: 18, Type: "concert", Title: "Six-Sept — concert du 7/6 (personne ne sait lequel est le bon)",
			StartsAt: d(2026, 6, 7, 21, 0, paris), PriceEUR: 7.6},
		{StarID: 36, VenueID: 1, Type: "conference", Title: "Le Prof de Go — « if err != nil » : la conférence (3 h)",
			StartsAt: d(2027, 4, 1, 9, 0, paris), PriceEUR: 0, CancelReason: ""},
		{StarID: 5, VenueID: 16, Type: "concert", Title: "DJ Quoicoubeh — soirée 100 % 2023",
			StartsAt: d(2023, 9, 15, 23, 0, paris), PriceEUR: 15},
		{StarID: 404, VenueID: 35, Type: "meetup", Title: "Rencontre secrète avec Introuvable",
			StartsAt: d(2027, 4, 1, 4, 4, paris), PriceEUR: 4.04},
	}
}

// ---------- Valeurs calculées à la volée ----------

// followersAt fait évoluer le nombre d'abonnés jour après jour :
// la même requête ne renvoie pas la même valeur demain.
func (s *Star) followersAt(now time.Time) int64 {
	ref := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	days := int64(now.Sub(ref).Hours() / 24)
	f := s.Followers + days*s.Growth
	if f < 0 {
		return 0
	}
	return f
}

func (e *Event) status(now time.Time) string {
	switch {
	case e.Cancelled:
		return "cancelled"
	case now.Before(e.StartsAt):
		return "upcoming"
	case now.Before(e.StartsAt.Add(3 * time.Hour)):
		return "ongoing"
	default:
		return "past"
	}
}
