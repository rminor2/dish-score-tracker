package main

import "math/rand"

// Points awarded for a made shot. A miss is worth 0.
// This mirrors the original Dr. Dish training logic: every make counts for 3.
const MakePoints = 3

// Player is a shooter tracked across a training session.
type Player struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Makes    int    `json:"makes"`
	Attempts int    `json:"attempts"`
	Points   int    `json:"points"`
}

// Percentage returns the player's shooting percentage as a whole number (0-100).
func (p Player) Percentage() int {
	if p.Attempts == 0 {
		return 0
	}
	return int(float64(p.Makes) / float64(p.Attempts) * 100.0)
}

// takeShot resolves a single shot attempt. skill is the player's make
// probability in [0,1]; it returns MakePoints on a make and 0 on a miss.
func takeShot(skill float64) int {
	if rand.Float64() < skill {
		return MakePoints
	}
	return 0
}

// RecordShot applies one resolved shot to a player.
func (p *Player) RecordShot(points int) {
	p.Attempts++
	p.Points += points
	if points > 0 {
		p.Makes++
	}
}
