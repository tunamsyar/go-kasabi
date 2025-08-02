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

func getRedisKey(sessionID string) string {
	return fmt.Sprintf("game_state:%s", sessionID)
}

func NewManager(s store.Store, sessionID string) *Manager {
	m := &Manager{store: s}
	m.restoreState(sessionID)
	return m
}

func (m *Manager) restoreState(sessionID string) {
	data, err := m.store.Load(getRedisKey(sessionID))
	if err == nil {
		var state core.GameState
		if err := json.Unmarshal(data, &state); err == nil {
			m.state = &state
			fmt.Printf("Restored game state for session %s\n", sessionID)

			return
		}
	}
	m.state = core.NewGameState()
	m.state.SessionID = sessionID

	fmt.Printf("Initialized new game state for session %s\n", sessionID)
}

func (m *Manager) saveState() {
	fmt.Printf("Save state fired: %s\n", m.state.SessionID)
	m.state.UpdatedAt = time.Now()
	data, _ := json.Marshal(m.state)
	if err := m.store.Save(getRedisKey(m.state.SessionID), data); err != nil {
		fmt.Printf("Failed to save state to Redis for %s: %v\n", m.state.SessionID, err)
	} else {
		fmt.Printf("State Saved for %s\n", m.state.SessionID)
	}
}

func (m *Manager) StartSession(playerID string, sessionID string, conn *core.WSConnection) {
	player, ok := m.state.Players[playerID]
	m.state.SessionID = sessionID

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
