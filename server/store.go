package main

import (
	"errors"
	"sort"
	"sync"
)

var ErrNotFound = errors.New("player not found")

// Store is the persistence boundary for players and their scores.
// The in-memory implementation below is used for local runs and tests;
// in production this interface is backed by PostgreSQL (see schema.sql).
type Store interface {
	AddPlayer(name string) (Player, error)
	RecordShot(playerID int64, points int) (Player, error)
	Leaderboard() ([]Player, error)
}

// MemoryStore is a thread-safe, in-memory Store implementation.
type MemoryStore struct {
	mu      sync.RWMutex
	nextID  int64
	players map[int64]*Player
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{players: make(map[int64]*Player)}
}

func (s *MemoryStore) AddPlayer(name string) (Player, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextID++
	p := &Player{ID: s.nextID, Name: name}
	s.players[p.ID] = p
	return *p, nil
}

func (s *MemoryStore) RecordShot(playerID int64, points int) (Player, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.players[playerID]
	if !ok {
		return Player{}, ErrNotFound
	}
	p.RecordShot(points)
	return *p, nil
}

// Leaderboard returns all players sorted by points (then makes) descending.
func (s *MemoryStore) Leaderboard() ([]Player, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Player, 0, len(s.players))
	for _, p := range s.players {
		out = append(out, *p)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Points != out[j].Points {
			return out[i].Points > out[j].Points
		}
		return out[i].Makes > out[j].Makes
	})
	return out, nil
}
