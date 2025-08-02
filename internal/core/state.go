package core

import "time"

type Player struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type GameState struct {
	SessionID string
	Players   map[string]*Player `json:"players"`
	UpdatedAt time.Time          `json:"updated_at"`
}

func NewGameState() *GameState {
	return &GameState{
		Players:   make(map[string]*Player),
		UpdatedAt: time.Now(),
	}
}
