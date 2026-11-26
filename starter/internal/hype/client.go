package hype

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// ErrNotFound permet aux appelants d'écrire errors.Is(err, hype.ErrNotFound).
var ErrNotFound = errors.New("ressource introuvable")

// APIError représente une réponse d'erreur de l'API (statut 4xx ou 5xx).
type APIError struct {
	Status        int
	Code          string
	Message       string
	RetryAfter    time.Duration
	retryAfterSet bool
}

func (e *APIError) Error() string {
	return fmt.Sprintf("API %d (%s) : %s", e.Status, e.Code, e.Message)
}

// Is rend errors.Is(err, ErrNotFound) vrai pour un 404.
func (e *APIError) Is(target error) bool {
	return target == ErrNotFound && e.Status == http.StatusNotFound
}

// Temporary indique si réessayer a un sens (429 ou 5xx).
func (e *APIError) Temporary() bool { return e.Status == http.StatusTooManyRequests || e.Status >= 500 }

func retryAfter(value string, now time.Time) (time.Duration, bool) {
	if value == "" {
		return 0, false
	}
	if seconds, err := strconv.Atoi(value); err == nil && seconds >= 0 {
		return time.Duration(seconds) * time.Second, true
	}
	if date, err := http.ParseTime(value); err == nil {
		if wait := date.Sub(now); wait > 0 {
			return wait, true
		}
		return 0, true
	}
	return 0, false
}

type Client struct {
	baseURL    string
	apiKey     string
	http       *http.Client
	MaxRetries int
}

// New crée un client. Le timeout est OBLIGATOIRE : sans lui, une API qui ne
// répond pas bloque votre serveur indéfiniment.
func New(baseURL, apiKey string, timeout time.Duration) *Client {
	return &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		apiKey:     apiKey,
		http:       &http.Client{Timeout: timeout},
		MaxRetries: 2,
	}
}

// get effectue GET baseURL+path, gère les erreurs, les retries et le JSON.
func (c *Client) get(ctx context.Context, path string, out any) error {
	for attempt := 0; ; attempt++ {
		apiErr, err := c.getOnce(ctx, path, out)
		if err != nil {
			return err
		}
		if apiErr == nil {
			return nil
		}
		if !apiErr.Temporary() || attempt >= c.MaxRetries {
			return apiErr
		}

		wait := apiErr.RetryAfter
		if !apiErr.retryAfterSet {
			wait = 300 * time.Millisecond * time.Duration(1<<attempt)
		}
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			if !timer.Stop() {
				<-timer.C
			}
			return ctx.Err()
		case <-timer.C:
		}
	}
}

func (c *Client) getOnce(ctx context.Context, path string, out any) (*APIError, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return nil, fmt.Errorf("créer la requête GET %s : %w", path, err)
	}
	req.Header.Set("X-API-Key", c.apiKey)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "hype-tracker-client/1.0")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("requête GET %s : %w", path, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= http.StatusBadRequest {
		var payload struct {
			Error struct {
				Code    string `json:"code"`
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
			payload.Error.Message = fmt.Sprintf("corps de réponse d'erreur illisible : %v", err)
		}
		if payload.Error.Message == "" {
			payload.Error.Message = "l'API n'a fourni aucun message d'erreur"
		}
		wait, hasRetryAfter := retryAfter(resp.Header.Get("Retry-After"), time.Now())
		return &APIError{
			Status:        resp.StatusCode,
			Code:          payload.Error.Code,
			Message:       payload.Error.Message,
			RetryAfter:    wait,
			retryAfterSet: hasRetryAfter,
		}, nil
	}

	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return nil, fmt.Errorf("décoder la réponse GET %s : %w", path, err)
	}
	return nil, nil
}

// getAllPages suit la pagination jusqu'à ce que links.next soit null.
func getAllPages[T any](ctx context.Context, c *Client, path string, query url.Values) ([]T, error) {
	values := make(url.Values, len(query)+2)
	for key, entries := range query {
		values[key] = append([]string(nil), entries...)
	}
	values.Set("limit", "50")

	var all []T
	for page := 1; ; page++ {
		values.Set("page", strconv.Itoa(page))
		requestPath := path + "?" + values.Encode()
		var result Page[T]
		if err := c.get(ctx, requestPath, &result); err != nil {
			return nil, err
		}
		all = append(all, result.Data...)
		if result.Links.Next == nil {
			return all, nil
		}
	}
}

func (c *Client) Stars(ctx context.Context) ([]Star, error) {
	return getAllPages[Star](ctx, c, "/stars", url.Values{})
}

func (c *Client) Star(ctx context.Context, id int) (Star, error) {
	var s Star
	err := c.get(ctx, fmt.Sprintf("/stars/%d", id), &s)
	return s, err
}

func (c *Client) Events(ctx context.Context) ([]Event, error) {
	return getAllPages[Event](ctx, c, "/events", url.Values{})
}

func (c *Client) StarEvents(ctx context.Context, id int) ([]Event, error) {
	var events []Event
	err := c.get(ctx, fmt.Sprintf("/stars/%d/events", id), &events)
	return events, err
}

func (c *Client) Venues(ctx context.Context) ([]Venue, error) {
	var venues []Venue
	err := c.get(ctx, "/venues", &venues)
	return venues, err
}

func (c *Client) Categories(ctx context.Context) ([]Category, error) {
	var categories []Category
	err := c.get(ctx, "/categories", &categories)
	return categories, err
}
