// Package hype est le client de l'API Hype Tracker.
// C'est la SEULE partie de l'application qui parle HTTP à l'API.
package hype

import "time"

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
	Emoji     string   `json:"emoji"`
	AvatarURL string   `json:"avatar_url"`
}

type Event struct {
	ID             int         `json:"id"`
	StarID         int         `json:"star_id"`
	VenueID        int         `json:"venue_id"`
	Type           string      `json:"type"`
	Title          string      `json:"title"`
	StartsAt       time.Time   `json:"starts_at"` // RFC 3339 : décodé directement en time.Time
	Status         string      `json:"status"`
	PostponedCount int         `json:"postponed_count"`
	PreviousDates  []time.Time `json:"previous_dates"`
	PriceEUR       float64     `json:"price_eur"`
	SoldOut        bool        `json:"sold_out"`
	CancelReason   string      `json:"cancel_reason,omitempty"`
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

type Category struct {
	Slug  string `json:"slug"`
	Label string `json:"label"`
	Stars int    `json:"stars"`
}

// Page est l'enveloppe des listes paginées (/stars, /events).
type Page[T any] struct {
	Data []T `json:"data"`
	Meta struct {
		Page       int `json:"page"`
		Limit      int `json:"limit"`
		Total      int `json:"total"`
		TotalPages int `json:"total_pages"`
	} `json:"meta"`
	Links struct {
		Next *string `json:"next"` // nil sur la dernière page
	} `json:"links"`
}
