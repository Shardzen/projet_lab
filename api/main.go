// Hype Tracker API — API REST locale pour le module « Consommation d'API ».
//
// Vous n'avez PAS besoin de lire ni de modifier ce code pour le module.
// Lancez-la (docker compose up, ou go run .), puis consommez-la depuis votre
// propre application. La documentation complète est dans api/README.md.
package main

import (
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	port := env("PORT", "8080")
	base := strings.TrimRight(env("BASE_URL", "http://localhost:"+port), "/")
	key := env("API_KEY", "flemme-maximale")
	seed := env("API_SEED", "hype")

	anchor := firstDayOfMonth(time.Now().UTC())
	if v := os.Getenv("API_ANCHOR"); v != "" {
		t, err := time.Parse("2006-01-02", v)
		if err != nil {
			log.Fatalf("API_ANCHOR invalide (%q), format attendu : AAAA-MM-JJ", v)
		}
		anchor = t
	}

	db := loadDB(seed, anchor)
	c := chaosFromEnv()

	log.Printf("Hype Tracker API : %s/api/v1", base)
	log.Printf("%d stars, %d lieux, %d événements (graine %q, ancrage %s)",
		len(db.stars), len(db.venues), len(db.events), seed, anchor.Format("2006-01-02"))
	log.Printf("clé d'API : %s (en-tête X-API-Key)", key)
	if c.active() {
		log.Printf("simulation active : latence=%v, taux d'erreur=%.0f%%, limite=%d req/s",
			c.latency, c.failRate*100, c.rateLimit)
	}

	srv := &server{db: db, base: base, key: key}
	log.Fatal(http.ListenAndServe(":"+port, c.middleware(srv.routes())))
}

func firstDayOfMonth(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
}
