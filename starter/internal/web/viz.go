package web

import (
	"math"

	"hype-app/internal/catalog"
)

// ---------- Carte : tuiles OpenStreetMap + points calculés en Go ----------

// La carte du monde au zoom 2 d'OpenStreetMap fait 4×4 tuiles de 256 px,
// soit 1024×1024 px en projection Web Mercator. On calcule en Go la position
// (x, y) de chaque lieu, puis on la place en SVG par-dessus les tuiles.
const mapZoom = 2
const mapSize = 256 << mapZoom // 1024

type Tile struct {
	Z, X, Y         int
	Left, Top, Size float64 // en % du cadre : la carte s'adapte à la largeur
}

type Marker struct {
	X, Y  float64
	Label string
	Count int
	R     float64
}

func mercator(lat, lon float64) (x, y float64) {
	lat = math.Max(-85.05, math.Min(85.05, lat))
	x = (lon + 180) / 360 * mapSize
	rad := lat * math.Pi / 180
	y = (1 - math.Log(math.Tan(rad)+1/math.Cos(rad))/math.Pi) / 2 * mapSize
	return
}

func tiles() []Tile {
	n := 1 << mapZoom
	out := []Tile{}
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			size := 100 / float64(n)
			out = append(out, Tile{Z: mapZoom, X: x, Y: y, Left: float64(x) * size, Top: float64(y) * size, Size: size})
		}
	}
	return out
}

// markers regroupe les événements par lieu : un point par lieu, taille selon le nombre.
func markers(events []catalog.EventView) []Marker {
	type acc struct {
		m Marker
	}
	byVenue := map[int]*acc{}
	order := []int{}
	for _, e := range events {
		a, ok := byVenue[e.Venue.ID]
		if !ok {
			x, y := mercator(e.Venue.Lat, e.Venue.Lon)
			a = &acc{Marker{X: x, Y: y, Label: e.Venue.Name + " — " + e.Venue.City}}
			byVenue[e.Venue.ID] = a
			order = append(order, e.Venue.ID)
		}
		a.m.Count++
	}
	out := []Marker{}
	for _, id := range order {
		m := byVenue[id].m
		m.R = 5 + 3*math.Sqrt(float64(m.Count))
		out = append(out, m)
	}
	return out
}

// ---------- Diagramme en barres SVG ----------

type Bar struct {
	Label string
	N     int
	Y     int
	W     float64
}

type BarChart struct {
	Bars   []Bar
	Height int
}

func barChart(counts []catalog.Count) BarChart {
	max := 1
	for _, c := range counts {
		if c.N > max {
			max = c.N
		}
	}
	ch := BarChart{Height: len(counts)*34 + 10}
	for i, c := range counts {
		ch.Bars = append(ch.Bars, Bar{Label: c.Label, N: c.N, Y: i*34 + 5, W: float64(c.N) / float64(max) * 400})
	}
	return ch
}
