package hype

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

// fakeAPI démarre un faux serveur : on teste le client sans dépendre de la vraie API.
func fakeAPI(t *testing.T, h http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	c := New(srv.URL, "test-key", 500*time.Millisecond)
	return c
}

func TestStarDecodesJSONAndSendsKey(t *testing.T) {
	c := fakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-API-Key") != "test-key" {
			w.WriteHeader(401)
			return
		}
		if r.URL.Path != "/stars/19" {
			t.Errorf("chemin appelé = %s, attendu /stars/19", r.URL.Path)
		}
		w.Write([]byte(`{"id":19,"name":"GTAttente","members":[],"followers":42}`))
	})
	s, err := c.Star(context.Background(), 19)
	if err != nil {
		t.Fatal(err)
	}
	if s.Name != "GTAttente" || s.Followers != 42 {
		t.Errorf("star décodée = %+v", s)
	}
}

func TestNotFoundIsDetectable(t *testing.T) {
	c := fakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(404)
		w.Write([]byte(`{"error":{"status":404,"code":"not_found","message":"nope"}}`))
	})
	_, err := c.Star(context.Background(), 999)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("errors.Is(err, ErrNotFound) = false, err = %v", err)
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Message != "nope" {
		t.Errorf("message d'erreur de l'API non récupéré : %v", err)
	}
}

func TestServerErrorIsRetried(t *testing.T) {
	var calls atomic.Int32
	c := fakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			w.WriteHeader(500)
			return
		}
		w.Write([]byte(`[]`))
	})
	if _, err := c.Venues(context.Background()); err != nil {
		t.Fatalf("après un 500 puis un 200, err = %v", err)
	}
	if calls.Load() != 2 {
		t.Errorf("appels = %d, attendu 2", calls.Load())
	}
}

func TestUnauthorizedIsNotRetried(t *testing.T) {
	var calls atomic.Int32
	c := fakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(401)
	})
	if _, err := c.Venues(context.Background()); err == nil {
		t.Fatal("un 401 doit renvoyer une erreur")
	}
	if calls.Load() != 1 {
		t.Errorf("un 401 a été réessayé %d fois", calls.Load()-1)
	}
}

func TestTimeout(t *testing.T) {
	c := fakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(2 * time.Second):
		case <-r.Context().Done():
		}
	})
	c.MaxRetries = 0
	start := time.Now()
	if _, err := c.Venues(context.Background()); err == nil {
		t.Fatal("une API qui ne répond pas doit provoquer une erreur")
	}
	if time.Since(start) > time.Second {
		t.Errorf("le timeout n'a pas été respecté (%v)", time.Since(start))
	}
}

func TestRetryAfterParsing(t *testing.T) {
	now := time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name      string
		header    string
		want      time.Duration
		wantFound bool
	}{
		{name: "seconds", header: "2", want: 2 * time.Second, wantFound: true},
		{name: "zero", header: "0", wantFound: true},
		{name: "past date", header: now.Add(-time.Minute).Format(http.TimeFormat), wantFound: true},
		{name: "missing", wantFound: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, found := retryAfter(tt.header, now)
			if got != tt.want || found != tt.wantFound {
				t.Errorf("retryAfter(%q) = (%v, %v), attendu (%v, %v)", tt.header, got, found, tt.want, tt.wantFound)
			}
		})
	}
}

func TestPaginationFollowsAllPages(t *testing.T) {
	c := fakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("page") {
		case "1":
			w.Write([]byte(`{"data":[{"id":1},{"id":2}],"meta":{"page":1,"total_pages":2},"links":{"next":"x"}}`))
		case "2":
			w.Write([]byte(`{"data":[{"id":67}],"meta":{"page":2,"total_pages":2},"links":{"next":null}}`))
		default:
			t.Errorf("page inattendue %q", r.URL.Query().Get("page"))
		}
	})
	stars, err := c.Stars(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(stars) != 3 || stars[2].ID != 67 {
		t.Errorf("stars = %+v", stars)
	}
}
