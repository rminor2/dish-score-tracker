package main

import "testing"

func TestRecordShot(t *testing.T) {
	var p Player
	p.RecordShot(MakePoints) // make
	p.RecordShot(0)          // miss
	p.RecordShot(MakePoints) // make

	if p.Attempts != 3 {
		t.Errorf("attempts = %d, want 3", p.Attempts)
	}
	if p.Makes != 2 {
		t.Errorf("makes = %d, want 2", p.Makes)
	}
	if p.Points != 2*MakePoints {
		t.Errorf("points = %d, want %d", p.Points, 2*MakePoints)
	}
	if p.Percentage() != 66 {
		t.Errorf("percentage = %d, want 66", p.Percentage())
	}
}

func TestTakeShotBounds(t *testing.T) {
	// skill 1.0 always makes; skill 0.0 never does.
	if got := takeShot(1.0); got != MakePoints {
		t.Errorf("takeShot(1.0) = %d, want %d", got, MakePoints)
	}
	if got := takeShot(0.0); got != 0 {
		t.Errorf("takeShot(0.0) = %d, want 0", got)
	}
}

func TestLeaderboardOrdering(t *testing.T) {
	s := NewMemoryStore()
	a, _ := s.AddPlayer("A")
	b, _ := s.AddPlayer("B")

	s.RecordShot(a.ID, MakePoints)              // A: 3
	s.RecordShot(b.ID, MakePoints)              // B: 3
	s.RecordShot(b.ID, MakePoints)              // B: 6

	board, err := s.Leaderboard()
	if err != nil {
		t.Fatal(err)
	}
	if len(board) != 2 {
		t.Fatalf("len(board) = %d, want 2", len(board))
	}
	if board[0].Name != "B" {
		t.Errorf("leader = %q, want B", board[0].Name)
	}
}
