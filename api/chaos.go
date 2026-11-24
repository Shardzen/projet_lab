package main

import (
	"log"
	"math/rand"
	"net"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"
)

// chaos simule les conditions d'une vraie API : lenteur, pannes, limite de débit.
type chaos struct {
	latency   time.Duration
	failRate  float64
	rateLimit int // requêtes par seconde et par IP, 0 = illimité

	mu      sync.Mutex
	window  int64
	counter map[string]int
}

func chaosFromEnv() *chaos {
	c := &chaos{counter: map[string]int{}}
	if v := os.Getenv("API_LATENCY"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			log.Fatalf("API_LATENCY invalide (%q), exemple : 500ms ou 2s", v)
		}
		c.latency = d
	}
	if v := os.Getenv("API_FAIL_RATE"); v != "" {
		f, err := strconv.ParseFloat(v, 64)
		if err != nil || f < 0 || f > 1 {
			log.Fatalf("API_FAIL_RATE invalide (%q), attendu entre 0 et 1", v)
		}
		c.failRate = f
	}
	if v := os.Getenv("API_RATE_LIMIT"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			log.Fatalf("API_RATE_LIMIT invalide (%q), attendu un entier", v)
		}
		c.rateLimit = n
	}
	return c
}

func (c *chaos) active() bool { return c.latency > 0 || c.failRate > 0 || c.rateLimit > 0 }

func (c *chaos) allow(ip string) bool {
	if c.rateLimit == 0 {
		return true
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	now := time.Now().Unix()
	if now != c.window {
		c.window = now
		c.counter = map[string]int{}
	}
	c.counter[ip]++
	return c.counter[ip] <= c.rateLimit
}

type recorder struct {
	http.ResponseWriter
	status int
}

func (r *recorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

var auraHeaders = []string{"+1000", "+67", "-500", "+9999", "0 (ouch)", "+404", "+2026"}

func (c *chaos) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &recorder{ResponseWriter: w, status: 200}
		defer func() {
			log.Printf("%-4s %-45s %d  %v", r.Method, r.URL.RequestURI(), rec.status, time.Since(start).Round(time.Millisecond))
		}()
		h := rec.Header()
		h.Set("X-Powered-By", "Flemme/2.0")
		h.Set("X-Aura", auraHeaders[rand.Intn(len(auraHeaders))])

		ip, _, _ := net.SplitHostPort(r.RemoteAddr)
		if !c.allow(ip) {
			h.Set("Retry-After", "1")
			writeError(rec, http.StatusTooManyRequests, "rate_limited", "Trop de requêtes. Respire, réessaie dans 1 seconde.")
			return
		}

		delay := c.latency
		if v := r.URL.Query().Get("delay"); v != "" {
			if d, err := time.ParseDuration(v); err == nil && d >= 0 && d <= 30*time.Second {
				delay = d
			}
		}
		if delay > 0 {
			select {
			case <-time.After(delay):
			case <-r.Context().Done(): // le client a abandonné (timeout côté client)
				return
			}
		}

		if v := r.URL.Query().Get("status"); v != "" {
			if code, err := strconv.Atoi(v); err == nil && code >= 400 && code <= 599 {
				writeError(rec, code, "simulated_error", "Erreur simulée via ?status="+v)
				return
			}
		}
		if c.failRate > 0 && rand.Float64() < c.failRate {
			writeError(rec, http.StatusInternalServerError, "internal_error", "Erreur interne simulée (API_FAIL_RATE). Le serveur fait une sieste.")
			return
		}

		next.ServeHTTP(rec, r)
	})
}
