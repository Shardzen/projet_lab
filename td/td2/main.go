package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const baseURL = "http://localhost:8080/api/v1"

var apiKey string

type Star struct {
	ID        int      `json:"id"`
	Name      string   `json:"name"`
	Genre     string   `json:"genre"`
	Followers int      `json:"followers"`
	DebutYear int      `json:"debut_year"`
	Members   []string `json:"members"`
}

type PaginatedStars struct {
	Data []Star `json:"data"`
	Meta struct {
		Page       int `json:"page"`
		TotalPages int `json:"total_pages"`
	} `json:"meta"`
	Links struct {
		Next *string `json:"next"`
		Prev *string `json:"prev"`
	} `json:"links"`
}

type Event struct {
	ID       int       `json:"id"`
	Title    string    `json:"title"`
	StartsAt time.Time `json:"starts_at"`
}

func doGet(client *http.Client, url string) (*http.Response, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-API-Key", apiKey)
	return client.Do(req)
}

func loadEnvFile(path string) error {
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("ouverture de %s : %w", path, err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for lineNumber := 1; scanner.Scan(); lineNumber++ {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, value, found := strings.Cut(line, "=")
		key = strings.TrimSpace(key)
		if !found || key == "" {
			return fmt.Errorf("%s:%d : ligne invalide", path, lineNumber)
		}
		if os.Getenv(key) != "" {
			continue
		}

		value = strings.TrimSpace(value)
		if len(value) >= 2 && ((value[0] == '"' && value[len(value)-1] == '"') ||
			(value[0] == '\'' && value[len(value)-1] == '\'')) {
			value = value[1 : len(value)-1]
		}
		if err := os.Setenv(key, value); err != nil {
			return fmt.Errorf("chargement de %s depuis %s : %w", key, path, err)
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("lecture de %s : %w", path, err)
	}
	return nil
}

func main() {
	if err := loadEnvFile(".env"); err != nil {
		fmt.Fprintln(os.Stderr, "Erreur :", err)
		return
	}
	apiKey = os.Getenv("X_API_KEY")
	if apiKey == "" {
		fmt.Fprintln(os.Stderr, "Erreur : définissez X_API_KEY dans le fichier .env ou dans l'environnement.")
		return
	}

	client := &http.Client{Timeout: 10 * time.Second}

	fmt.Println("1. REQUÊTE BRUTE")
	resp1, err := doGet(client, baseURL+"/stars/19")
	if err != nil {
		fmt.Println("Erreur :", err)
		return
	}

	defer resp1.Body.Close()

	fmt.Println("Statut :", resp1.StatusCode)
	body, err := io.ReadAll(resp1.Body)
	if err != nil {
		fmt.Println("Erreur lecture :", err)
		return
	}
	fmt.Println("Corps brut :", string(body))

	fmt.Println("\n 2. DÉCODAGE D'UNE STAR (SOLO & GROUPE) ")

	respSolo, err := doGet(client, baseURL+"/stars/19")
	if err != nil {
		fmt.Println("Erreur :", err)
		return
	}
	defer respSolo.Body.Close()

	var solo Star
	if err := json.NewDecoder(respSolo.Body).Decode(&solo); err != nil {
		fmt.Println("Erreur JSON solo :", err)
		return
	}
	fmt.Printf("%s (%s) — %d abonnés\n", solo.Name, solo.Genre, solo.Followers)
	fmt.Printf("Members (solo) : %v (is nil: %v)\n", solo.Members, solo.Members == nil)

	respGroup, err := doGet(client, baseURL+"/stars/3")
	if err != nil {
		fmt.Println("Erreur :", err)
		return
	}
	defer respGroup.Body.Close()

	var group Star
	if err := json.NewDecoder(respGroup.Body).Decode(&group); err != nil {
		fmt.Println("Erreur JSON groupe :", err)
		return
	}
	fmt.Printf("%s (%s) — %d abonnés\n", group.Name, group.Genre, group.Followers)
	fmt.Printf("Members (groupe) : %v\n", group.Members)

	fmt.Println("\n3. LISTE PAGINÉE")
	respList, err := doGet(client, baseURL+"/stars")
	if err != nil {
		fmt.Println("Erreur :", err)
		return
	}
	defer respList.Body.Close()

	var pageResp PaginatedStars
	if err := json.NewDecoder(respList.Body).Decode(&pageResp); err != nil {
		fmt.Println("Erreur JSON liste :", err)
		return
	}

	for _, s := range pageResp.Data {
		fmt.Printf("- %s (%s)\n", s.Name, s.Genre)
	}
	fmt.Printf("Page %d / %d\n", pageResp.Meta.Page, pageResp.Meta.TotalPages)
	if pageResp.Links.Next != nil {
		fmt.Println("Lien page suivante :", *pageResp.Links.Next)
	}

	fmt.Println("\n4. LES DATES")
	respEvents, err := doGet(client, baseURL+"/stars/19/events")
	if err != nil {
		fmt.Println("Erreur :", err)
		return
	}
	defer respEvents.Body.Close()

	var events []Event
	if err := json.NewDecoder(respEvents.Body).Decode(&events); err != nil {
		fmt.Println("Erreur JSON events :", err)
		return
	}

	loc, err := time.LoadLocation("Europe/Paris")
	if err != nil {
		fmt.Println("Erreur fuseau horaire :", err)
		return
	}

	for _, ev := range events {
		parisTime := ev.StartsAt.In(loc)
		fmt.Printf("- %s : %s\n", ev.Title, parisTime.Format("02/01/2006 15:04 MST"))
	}
}
