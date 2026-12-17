package main

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strconv"
)

const (
	minSweaterScore = 1
	maxSweaterScore = 10
	// Used when DEFAULT_SWEATER_SCORE is not set or invalid
	fallbackSweaterScore = 5
)

type Workshop struct {
	Name         string   `json:"name"`
	Date         string   `json:"date"`
	Presentator  string   `json:"presentator"`
	Participants []string `json:"participants"`
	SweaterScore int      `json:"sweaterScore"`
}

// defaultSweaterScore reads DEFAULT_SWEATER_SCORE from the environment.
// An unset or invalid value falls back to fallbackSweaterScore.
func defaultSweaterScore() int {
	raw := os.Getenv("DEFAULT_SWEATER_SCORE")
	if raw == "" {
		return fallbackSweaterScore
	}
	score, err := strconv.Atoi(raw)
	if err != nil || validateSweaterScore(score) != nil {
		slog.Warn("Invalid DEFAULT_SWEATER_SCORE, using fallback", "value", raw, "fallback", fallbackSweaterScore)
		return fallbackSweaterScore
	}
	return score
}

func validateSweaterScore(score int) error {
	if score < minSweaterScore || score > maxSweaterScore {
		return fmt.Errorf("sweaterScore must be between %d and %d, got %d", minSweaterScore, maxSweaterScore, score)
	}
	return nil
}

var workshop = Workshop{
	Name:         "ALM Workshop",
	Date:         "17/12/2026",
	Presentator:  "AE Consultants",
	Participants: []string{"John Doe", "Mary Little Lamb", "Chuck Norris", "Tom Kluskens"},
	SweaterScore: defaultSweaterScore(),
}

func getWorkshopHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	// Encode the struct to JSON and write it to the response
	json.NewEncoder(w).Encode(workshop)
}

func postWorkshopHandler(w http.ResponseWriter, r *http.Request) {
	// Decode the incoming JSON data into a new Workshop struct.
	// A sweaterScore that is left out of the request keeps the default.
	newWorkshop := Workshop{SweaterScore: defaultSweaterScore()}
	err := json.NewDecoder(r.Body).Decode(&newWorkshop)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Invalid JSON data"))
		return
	}

	if err := validateSweaterScore(newWorkshop.SweaterScore); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(err.Error()))
		return
	}

	// Update the workshop details
	workshop = newWorkshop

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(workshop)
}

func WorkshopHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		getWorkshopHandler(w, r)
	case "POST":
		postWorkshopHandler(w, r)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
		w.Write([]byte("Method not allowed"))
	}
}
