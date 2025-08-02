package session

import (
	"encoding/json"
	"fmt"
	"go-kasabi/internal/core"
	"go-kasabi/internal/store"
	"time"
)

const redisKey = "game_state"

type Manager struct {
	store store.Store
	state *core.GameState
}

func NewManager(s store.Store) *Manager {
	m := &Manager{store: s}
	m.restoreState()
	return m
}

func (m *Manager) restoreState() {
	data, err := m.store.Load(redisKey)
	if err == nil {
		var state core.GameState
		if err := json.Unmarshal(data, &state); err == nil {
			m.state = &state
			fmt.Println("Restored game state from Redis")
			return
		}
	}
	m.state = core.NewGameState()
	fmt.Println("Initialized new game state")
}

func (m *Manager) saveState() {
	m.state.UpdatedAt = time.Now()
	data, _ := json.Marshal(m.state)
	_ = m.store.Save(redisKey, data)
}

func (m *Manager) StartSession(playerID string, conn *core.WSConnection) {
	player, ok := m.state.Players[playerID]
	if !ok {
		player = &core.Player{ID: playerID, Name: "Player" + playerID}
		m.state.Players[playerID] = player
		m.saveState()
	}
	m.syncState(conn)
	go m.listen(conn, playerID)
}

func (m *Manager) syncState(conn *core.WSConnection) {
	data, _ := json.Marshal(m.state)
	_ = conn.Send(data)
}

func (m *Manager) listen(conn *core.WSConnection, pid string) {
	for {
		msg, err := conn.Receive()
		if err != nil {
			fmt.Println("Disconnected:", pid)
			m.saveState()
			return
		}
		fmt.Printf("[%s] %s\n", pid, msg)
	}
}
