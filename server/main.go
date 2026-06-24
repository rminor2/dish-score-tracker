// Command dishscoretracker is a small JSON HTTP API for tracking basketball
// shooting sessions on Dr. Dish training machines: register players, record
// shots, and serve a live leaderboard.
//
// It ships with an in-memory store so it runs with zero dependencies
// (`go run .`). In production the same Store interface is backed by
// PostgreSQL using the schema in schema.sql.
package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
)

type server struct {
	store Store
}

func main() {
	srv := &server{store: NewMemoryStore()}

	mux := http.NewServeMux()
	mux.HandleFunc("/health", srv.handleHealth)
	mux.HandleFunc("/leaderboard", srv.handleLeaderboard)
	mux.HandleFunc("/players", srv.handlePlayers)   // POST /players
	mux.HandleFunc("/players/", srv.handlePlayerSub) // POST /players/{id}/shots

	addr := ":" + port()
	log.Printf("dish-score-tracker listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, withJSON(mux)))
}

func port() string {
	if p := os.Getenv("PORT"); p != "" {
		return p
	}
	return "8080"
}

// withJSON sets a JSON content type on every response.
func withJSON(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		next.ServeHTTP(w, r)
	})
}

func (s *server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *server) handlePlayers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "use POST to add a player")
		return
	}
	var body struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Name == "" {
		writeError(w, http.StatusBadRequest, "a non-empty \"name\" is required")
		return
	}
	p, err := s.store.AddPlayer(body.Name)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not add player")
		return
	}
	writeJSON(w, http.StatusCreated, p)
}

// handlePlayerSub routes POST /players/{id}/shots.
func (s *server) handlePlayerSub(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/players/")
	parts := strings.Split(rest, "/")
	if len(parts) != 2 || parts[1] != "shots" {
		writeError(w, http.StatusNotFound, "unknown route")
		return
	}
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "use POST to record a shot")
		return
	}
	id, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid player id")
		return
	}
	s.recordShot(w, r, id)
}

func (s *server) recordShot(w http.ResponseWriter, r *http.Request, id int64) {
	// Optional body: {"made": true} records a make; {"skill": 0.6} lets the
	// server resolve the shot from the player's make probability.
	var body struct {
		Made  *bool    `json:"made"`
		Skill *float64 `json:"skill"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)

	points := 0
	switch {
	case body.Made != nil && *body.Made:
		points = MakePoints
	case body.Made != nil && !*body.Made:
		points = 0
	case body.Skill != nil:
		points = takeShot(*body.Skill)
	default:
		points = takeShot(0.5) // even odds, matching the original simulator
	}

	p, err := s.store.RecordShot(id, points)
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, "player not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not record shot")
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (s *server) handleLeaderboard(w http.ResponseWriter, _ *http.Request) {
	board, err := s.store.Leaderboard()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load leaderboard")
		return
	}
	writeJSON(w, http.StatusOK, board)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
