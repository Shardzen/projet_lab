package web

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"hype-app/internal/catalog"
	"hype-app/internal/hype"
)

type pageAPI struct{}

func (pageAPI) Stars(context.Context) ([]hype.Star, error) {
	return []hype.Star{{
		ID: 1, Name: "Délulu Céline", Bio: "Une bio", AvatarURL: "/avatar.jpg",
		Aura: 1200, Followers: 3456, Members: []string{"Alice"},
	}}, nil
}

func (pageAPI) Events(context.Context) ([]hype.Event, error) {
	return []hype.Event{{
		ID: 2, StarID: 1, VenueID: 3, Title: "Concert", StartsAt: time.Date(2026, 6, 1, 18, 0, 0, 0, time.UTC),
		Status: "upcoming", PostponedCount: 2, PriceEUR: 19.5,
	}}, nil
}

func (pageAPI) Venues(context.Context) ([]hype.Venue, error) {
	return []hype.Venue{{ID: 3, Name: "Salle", City: "Paris", Country: "France"}}, nil
}

func (pageAPI) Categories(context.Context) ([]hype.Category, error) {
	return nil, nil
}

func TestStarPageRendersDetailsAndEvents(t *testing.T) {
	app, err := New(catalog.NewStore(pageAPI{}, time.Minute), "../../templates")
	if err != nil {
		t.Fatal(err)
	}

	rec := httptest.NewRecorder()
	app.Routes().ServeHTTP(rec, httptest.NewRequest("GET", "/stars/1", nil))

	if rec.Code != 200 {
		t.Fatalf("statut = %d, attendu 200: %s", rec.Code, rec.Body.String())
	}
	for _, content := range []string{
		"Délulu Céline", "Une bio", "Alice", "Concert", "Paris", "reporté ×2", "19,50 €",
	} {
		if !strings.Contains(rec.Body.String(), content) {
			t.Errorf("la page ne contient pas %q", content)
		}
	}
}
