package main

import (
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

type server struct {
	db   *DB
	base string
	key  string
}

// ---------- Réponses JSON ----------

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}

func writeError(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, map[string]any{
		"error": map[string]any{"status": status, "code": code, "message": msg},
	})
}

// ---------- Représentations ----------

func (s *server) starJSON(st *Star, now time.Time) map[string]any {
	members := st.Members
	if members == nil {
		members = []string{}
	}
	return map[string]any{
		"id":         st.ID,
		"slug":       st.Slug,
		"name":       st.Name,
		"category":   st.Category,
		"genre":      st.Genre,
		"bio":        st.Bio,
		"members":    members,
		"debut_year": st.DebutYear,
		"aura":       st.Aura,
		"followers":  st.followersAt(now),
		"emoji":      st.Emoji,
		"avatar_url": fmt.Sprintf("%s/api/v1/avatars/%s", s.base, st.Slug),
		"links": map[string]string{
			"self":   fmt.Sprintf("%s/api/v1/stars/%d", s.base, st.ID),
			"events": fmt.Sprintf("%s/api/v1/stars/%d/events", s.base, st.ID),
		},
	}
}

func (s *server) eventJSON(e *Event, now time.Time) map[string]any {
	prev := []string{}
	for _, p := range e.PreviousDates {
		prev = append(prev, p.Format(time.RFC3339))
	}
	m := map[string]any{
		"id":              e.ID,
		"star_id":         e.StarID,
		"venue_id":        e.VenueID,
		"type":            e.Type,
		"title":           e.Title,
		"starts_at":       e.StartsAt.Format(time.RFC3339),
		"status":          e.status(now),
		"postponed_count": len(prev),
		"previous_dates":  prev,
		"price_eur":       e.PriceEUR,
		"sold_out":        e.SoldOut && e.status(now) == "upcoming",
		"links": map[string]string{
			"self":  fmt.Sprintf("%s/api/v1/events/%d", s.base, e.ID),
			"star":  fmt.Sprintf("%s/api/v1/stars/%d", s.base, e.StarID),
			"venue": fmt.Sprintf("%s/api/v1/venues/%d", s.base, e.VenueID),
		},
	}
	if e.Cancelled {
		m["cancel_reason"] = e.CancelReason
	}
	return m
}

func (s *server) venueJSON(v *Venue) map[string]any {
	return map[string]any{
		"id": v.ID, "name": v.Name, "city": v.City, "country": v.Country, "country_code": v.CountryCode,
		"lat": v.Lat, "lon": v.Lon, "capacity": v.Capacity,
		"links": map[string]string{
			"self":   fmt.Sprintf("%s/api/v1/venues/%d", s.base, v.ID),
			"events": fmt.Sprintf("%s/api/v1/venues/%d/events", s.base, v.ID),
		},
	}
}

// ---------- Pagination ----------

type page struct{ number, limit int }

func parsePage(w http.ResponseWriter, r *http.Request) (page, bool) {
	p := page{number: 1, limit: 10}
	q := r.URL.Query()
	if v := q.Get("page"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			writeError(w, 400, "bad_request", "page doit être un entier ≥ 1")
			return p, false
		}
		p.number = n
	}
	if v := q.Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			writeError(w, 400, "bad_request", "limit doit être un entier ≥ 1")
			return p, false
		}
		if n > 50 {
			writeError(w, 400, "bad_request", "limit maximum : 50. Calme-toi, on n'est pas pressés.")
			return p, false
		}
		p.limit = n
	}
	return p, true
}

func (s *server) paginate(r *http.Request, items []map[string]any, p page) map[string]any {
	total := len(items)
	pages := int(math.Ceil(float64(total) / float64(p.limit)))
	start := (p.number - 1) * p.limit
	end := start + p.limit
	if start > total {
		start = total
	}
	if end > total {
		end = total
	}
	link := func(n int) any {
		if n < 1 || n > pages {
			return nil
		}
		q := r.URL.Query()
		q.Set("page", strconv.Itoa(n))
		q.Set("limit", strconv.Itoa(p.limit))
		q.Del("api_key")
		return s.base + r.URL.Path + "?" + q.Encode()
	}
	return map[string]any{
		"data": items[start:end],
		"meta": map[string]any{"page": p.number, "limit": p.limit, "total": total, "total_pages": pages},
		"links": map[string]any{
			"self": link(p.number), "next": link(p.number + 1), "prev": link(p.number - 1),
			"first": link(1), "last": link(pages),
		},
	}
}

// ---------- Authentification ----------

func (s *server) auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		key := r.Header.Get("X-API-Key")
		if key == "" {
			if q := r.URL.Query().Get("api_key"); q != "" {
				key = q
				w.Header().Set("X-Warning", "Clé d'API passée dans l'URL : elle finit dans les logs et l'historique. Utilisez l'en-tête X-API-Key.")
			}
		}
		if key == "" {
			w.Header().Set("WWW-Authenticate", `ApiKey header="X-API-Key"`)
			writeError(w, 401, "missing_api_key", "Il manque l'en-tête X-API-Key. Pas de clé, pas de chocolat.")
			return
		}
		if subtle.ConstantTimeCompare([]byte(key), []byte(s.key)) != 1 {
			writeError(w, 401, "invalid_api_key", "Clé d'API invalide. Bien essayé.")
			return
		}
		next(w, r)
	}
}

// ---------- Routes ----------

func (s *server) routes() *http.ServeMux {
	mux := http.NewServeMux()
	a := s.auth

	mux.HandleFunc("GET /api/v1", s.index)
	mux.HandleFunc("GET /api/v1/{$}", s.index)
	mux.HandleFunc("GET /api/v1/categories", a(s.categories))
	mux.HandleFunc("GET /api/v1/stars", a(s.listStars))
	mux.HandleFunc("GET /api/v1/stars/{id}", a(s.getStar))
	mux.HandleFunc("GET /api/v1/stars/{id}/events", a(s.starEvents))
	mux.HandleFunc("GET /api/v1/events", a(s.listEvents))
	mux.HandleFunc("GET /api/v1/events/{id}", a(s.getEvent))
	mux.HandleFunc("GET /api/v1/venues", a(s.listVenues))
	mux.HandleFunc("GET /api/v1/venues/{id}", a(s.getVenue))
	mux.HandleFunc("GET /api/v1/venues/{id}/events", a(s.venueEvents))
	mux.HandleFunc("GET /api/v1/avatars/{slug}", s.avatar) // sans clé : une balise <img> n'envoie pas d'en-tête
	mux.HandleFunc("GET /api/v1/teapot", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusTeapot, "im_a_teapot", "Je suis une théière. Je ne fais pas le café. (RFC 2324, c'est sérieux.)")
	})
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && strings.HasPrefix(r.URL.Path, "/api/v1/") {
			w.Header().Set("Allow", "GET")
			writeError(w, 405, "method_not_allowed", "Cette API est en lecture seule : seul GET est accepté.")
			return
		}
		writeError(w, 404, "not_found", "Route inconnue. Commencez par GET /api/v1")
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.Redirect(w, r, "/api/v1", http.StatusFound)
			return
		}
		writeError(w, 404, "not_found", "Route inconnue. Commencez par GET /api/v1")
	})
	return mux
}

func (s *server) index(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]any{
		"name":    "Hype Tracker API",
		"version": "1.0",
		"message": "Bienvenue ! Toutes les routes sauf celle-ci et les avatars demandent l'en-tête X-API-Key.",
		"endpoints": map[string]string{
			"categories":   s.base + "/api/v1/categories",
			"stars":        s.base + "/api/v1/stars?page=1&limit=10&category=",
			"star":         s.base + "/api/v1/stars/{id}",
			"star_events":  s.base + "/api/v1/stars/{id}/events",
			"events":       s.base + "/api/v1/events?page=1&limit=10&status=&star_id=&venue_id=",
			"event":        s.base + "/api/v1/events/{id}",
			"venues":       s.base + "/api/v1/venues",
			"venue":        s.base + "/api/v1/venues/{id}",
			"venue_events": s.base + "/api/v1/venues/{id}/events",
			"avatar":       s.base + "/api/v1/avatars/{slug}",
		},
		"server_time": time.Now().UTC().Format(time.RFC3339),
	})
}

var categoryLabels = map[string]string{
	"musique": "Musique", "sport": "Sport", "stream": "Stream & gaming", "influence": "Influence",
	"cuisine": "Cuisine", "tech": "Tech & IA", "humour": "Humour",
}

func (s *server) categories(w http.ResponseWriter, r *http.Request) {
	counts := map[string]int{}
	for _, st := range s.db.stars {
		if !st.Hidden {
			counts[st.Category]++
		}
	}
	out := []map[string]any{}
	for slug, n := range counts {
		out = append(out, map[string]any{"slug": slug, "label": categoryLabels[slug], "stars": n})
	}
	sort.Slice(out, func(i, j int) bool { return out[i]["slug"].(string) < out[j]["slug"].(string) })
	writeJSON(w, 200, out)
}

func (s *server) listStars(w http.ResponseWriter, r *http.Request) {
	p, ok := parsePage(w, r)
	if !ok {
		return
	}
	cat := r.URL.Query().Get("category")
	if cat != "" {
		if _, known := categoryLabels[cat]; !known {
			writeError(w, 400, "bad_request", fmt.Sprintf("catégorie %q inconnue, voir GET /api/v1/categories", cat))
			return
		}
	}
	now := time.Now()
	items := []map[string]any{}
	for i := range s.db.stars {
		st := &s.db.stars[i]
		if st.Hidden || (cat != "" && st.Category != cat) {
			continue
		}
		items = append(items, s.starJSON(st, now))
	}
	writeJSON(w, 200, s.paginate(r, items, p))
}

func pathID(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, 400, "bad_request", "l'identifiant doit être un entier")
		return 0, false
	}
	return id, true
}

func (s *server) findStar(w http.ResponseWriter, r *http.Request) (*Star, bool) {
	id, ok := pathID(w, r)
	if !ok {
		return nil, false
	}
	st, found := s.db.starByID[id]
	if !found {
		msg := fmt.Sprintf("Aucune star avec l'id %d. Elle a peut-être perdu toute son aura.", id)
		if id == 0 {
			msg = "La star 0 n'existe pas. Comme ton aura un lundi matin."
		}
		writeError(w, 404, "not_found", msg)
		return nil, false
	}
	return st, true
}

func (s *server) getStar(w http.ResponseWriter, r *http.Request) {
	if st, ok := s.findStar(w, r); ok {
		if st.ID == 404 {
			w.Header().Set("X-Easter-Egg", "Vous avez trouvé la star 404, et c'est un 200.")
		}
		writeJSON(w, 200, s.starJSON(st, time.Now()))
	}
}

func (s *server) eventsWhere(keep func(*Event) bool) []map[string]any {
	now := time.Now()
	out := []map[string]any{}
	for i := range s.db.events {
		if keep(&s.db.events[i]) {
			out = append(out, s.eventJSON(&s.db.events[i], now))
		}
	}
	return out
}

func (s *server) starEvents(w http.ResponseWriter, r *http.Request) {
	if st, ok := s.findStar(w, r); ok {
		writeJSON(w, 200, s.eventsWhere(func(e *Event) bool { return e.StarID == st.ID }))
	}
}

var statuses = map[string]bool{"upcoming": true, "ongoing": true, "past": true, "cancelled": true}

func (s *server) listEvents(w http.ResponseWriter, r *http.Request) {
	p, ok := parsePage(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	status := q.Get("status")
	if status != "" && !statuses[status] {
		writeError(w, 400, "bad_request", "status doit valoir upcoming, ongoing, past ou cancelled")
		return
	}
	intParam := func(name string) (int, bool) {
		v := q.Get(name)
		if v == "" {
			return 0, true
		}
		n, err := strconv.Atoi(v)
		if err != nil {
			writeError(w, 400, "bad_request", name+" doit être un entier")
			return 0, false
		}
		return n, true
	}
	starID, ok1 := intParam("star_id")
	if !ok1 {
		return
	}
	venueID, ok2 := intParam("venue_id")
	if !ok2 {
		return
	}
	now := time.Now()
	items := s.eventsWhere(func(e *Event) bool {
		if s.db.starByID[e.StarID].Hidden && starID != e.StarID {
			return false
		}
		return (status == "" || e.status(now) == status) &&
			(starID == 0 || e.StarID == starID) &&
			(venueID == 0 || e.VenueID == venueID)
	})
	writeJSON(w, 200, s.paginate(r, items, p))
}

func (s *server) getEvent(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	e, found := s.db.eventByID[id]
	if !found {
		writeError(w, 404, "not_found", fmt.Sprintf("Aucun événement avec l'id %d. Il a dû être reporté.", id))
		return
	}
	writeJSON(w, 200, s.eventJSON(e, time.Now()))
}

func (s *server) listVenues(w http.ResponseWriter, r *http.Request) {
	out := []map[string]any{}
	for i := range s.db.venues {
		out = append(out, s.venueJSON(&s.db.venues[i]))
	}
	writeJSON(w, 200, out)
}

func (s *server) findVenue(w http.ResponseWriter, r *http.Request) (*Venue, bool) {
	id, ok := pathID(w, r)
	if !ok {
		return nil, false
	}
	v, found := s.db.venueByID[id]
	if !found {
		writeError(w, 404, "not_found", fmt.Sprintf("Aucun lieu avec l'id %d. Même le GPS est perdu.", id))
		return nil, false
	}
	return v, true
}

func (s *server) getVenue(w http.ResponseWriter, r *http.Request) {
	if v, ok := s.findVenue(w, r); ok {
		writeJSON(w, 200, s.venueJSON(v))
	}
}

func (s *server) venueEvents(w http.ResponseWriter, r *http.Request) {
	if v, ok := s.findVenue(w, r); ok {
		writeJSON(w, 200, s.eventsWhere(func(e *Event) bool {
			return e.VenueID == v.ID && !s.db.starByID[e.StarID].Hidden
		}))
	}
}

// ---------- Avatars ----------

// avatar sert data/avatars/<slug>.jpg ou .png s'il existe (images générées
// par le formateur), sinon un visuel SVG généré à partir du nom.
func (s *server) avatar(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimSuffix(strings.TrimSuffix(strings.TrimSuffix(r.PathValue("slug"), ".svg"), ".png"), ".jpg")
	var st *Star
	for i := range s.db.stars {
		if s.db.stars[i].Slug == slug {
			st = &s.db.stars[i]
		}
	}
	if st == nil {
		writeError(w, 404, "not_found", "avatar introuvable")
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=86400")
	for _, ext := range []string{".jpg", ".png"} {
		ctype := map[string]string{".jpg": "image/jpeg", ".png": "image/png"}[ext]
		if dir := os.Getenv("AVATARS_DIR"); dir != "" {
			path := filepath.Join(dir, slug+ext)
			if _, err := os.Stat(path); err == nil {
				http.ServeFile(w, r, path)
				return
			}
		}
		if raw, err := dataFS.ReadFile("data/avatars/" + slug + ext); err == nil {
			w.Header().Set("Content-Type", ctype)
			w.Write(raw)
			return
		}
	}
	w.Header().Set("Content-Type", "image/svg+xml")
	fmt.Fprint(w, placeholder(st))
}

func placeholder(st *Star) string {
	h := fnv.New32a()
	h.Write([]byte(st.Name))
	hue := h.Sum32() % 360
	initials := ""
	for _, word := range strings.Fields(st.Name) {
		r := []rune(word)
		if len([]rune(initials)) < 2 && len(r) > 0 && (r[0] >= 'A' && r[0] <= 'Z' || r[0] >= 'a' && r[0] <= 'z' || r[0] > 127) && r[0] != '«' {
			initials += strings.ToUpper(string(r[0]))
		}
	}
	esc := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="400" height="400" viewBox="0 0 400 400">
<defs><radialGradient id="g" cx="0.3" cy="0.3" r="0.9">
<stop offset="0" stop-color="hsl(%d,75%%,60%%)"/><stop offset="1" stop-color="hsl(%d,70%%,30%%)"/></radialGradient></defs>
<rect width="400" height="400" fill="url(#g)"/>
<text x="200" y="150" font-size="90" text-anchor="middle" dominant-baseline="middle">%s</text>
<text x="200" y="265" font-family="Helvetica,Arial,sans-serif" font-size="110" font-weight="800" fill="#fff" text-anchor="middle" dominant-baseline="middle">%s</text>
<text x="200" y="365" font-family="Helvetica,Arial,sans-serif" font-size="24" fill="#ffffffdd" text-anchor="middle">%s</text>
</svg>`, hue, (hue+50)%360, st.Emoji, esc.Replace(initials), esc.Replace(st.Name))
}
