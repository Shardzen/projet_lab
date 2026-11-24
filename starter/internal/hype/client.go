package hype

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ErrNotFound permet aux appelants d'écrire errors.Is(err, hype.ErrNotFound).
var ErrNotFound = errors.New("ressource introuvable")

// APIError représente une réponse d'erreur de l'API (statut 4xx ou 5xx).
type APIError struct {
	Status  int
	Code    string
	Message string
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

// get effectue GET baseURL+path, gère les erreurs et décode le JSON dans out.
//
// TODO (TD2 puis TD3) :
//  1. Construire la requête avec http.NewRequestWithContext.
//  2. Ajouter les en-têtes X-API-Key, Accept et User-Agent.
//  3. Envoyer la requête avec c.http.Do et TOUJOURS fermer resp.Body.
//  4. Si resp.StatusCode >= 400 : renvoyer un *APIError rempli avec le JSON
//     d'erreur de l'API ({"error":{"code":..., "message":...}}).
//  5. Sinon, décoder le JSON dans out.
//  6. (TD3) Réessayer jusqu'à c.MaxRetries fois si l'erreur est temporaire
//     (429 ou 5xx), avec une petite pause entre deux essais. Jamais pour un 4xx.
func (c *Client) get(ctx context.Context, path string, out any) error {
	return errors.New("TODO : implémenter Client.get")
}

// getAllPages suit la pagination jusqu'à la dernière page.
//
// TODO (TD3) : appeler path?page=1&limit=50, puis page=2… tant que
// links.next n'est pas null. Concaténer les champs data.
func getAllPages[T any](ctx context.Context, c *Client, path string, query url.Values) ([]T, error) {
	return nil, errors.New("TODO : implémenter getAllPages")
}

func (c *Client) Stars(ctx context.Context) ([]Star, error) {
	return getAllPages[Star](ctx, c, "/stars", url.Values{})
}

func (c *Client) Star(ctx context.Context, id int) (Star, error) {
	var s Star
	err := c.get(ctx, fmt.Sprintf("/stars/%d", id), &s)
	return s, err
}

// TODO : Events (paginé, comme Stars), StarEvents (/stars/{id}/events),
// Venues (/venues) et Categories (/categories). Les signatures sont données.

func (c *Client) Events(ctx context.Context) ([]Event, error) {
	return nil, errors.New("TODO : implémenter Client.Events")
}

func (c *Client) StarEvents(ctx context.Context, id int) ([]Event, error) {
	return nil, errors.New("TODO : implémenter Client.StarEvents")
}

func (c *Client) Venues(ctx context.Context) ([]Venue, error) {
	return nil, errors.New("TODO : implémenter Client.Venues")
}

func (c *Client) Categories(ctx context.Context) ([]Category, error) {
	return nil, errors.New("TODO : implémenter Client.Categories")
}
