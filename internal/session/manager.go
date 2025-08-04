package session

import (
	"encoding/json"
	"fmt"
	"go-kasabi/internal/core"
	"go-kasabi/internal/store"
	"time"
)

type Manager struct {
	store       store.Store
	state       *core.GameState
	connections map[string]*core.WSConnection
}

func getRedisKey(sessionID string) string {
	return fmt.Sprintf("game_state:%s", sessionID)
}

func NewManager(s store.Store, sessionID string) *Manager {
	m := &Manager{store: s, connections: make(map[string]*core.WSConnection)}
	m.restoreState(sessionID)
	return m
}

func (m *Manager) broadcast(message []byte) {
	for _, conn := range m.connections {
		conn.Send(message)
	}
}

func (m *Manager) removeConnection(playerID string) {
	delete(m.connections, playerID)
	delete(m.state.Players, playerID)

	message := fmt.Sprintf("Player %s has left the session.", playerID)
	m.broadcast([]byte(message))

	data, err := json.Marshal(m.state)
	if err != nil {
		fmt.Println("Error marshalling game state:", err)
		return
	}
	m.saveState()
	m.broadcast(data)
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
	if _, playerExists := m.state.Players[playerID]; playerExists {
		if _, connected := m.connections[playerID]; connected {
			fmt.Printf("Player %s is already connected in session %s\n", playerID, sessionID)
			_ = conn.Send([]byte("Player already connected in this session."))
			conn.Close()
			return
		}
	}

	player, ok := m.state.Players[playerID]
	m.state.SessionID = sessionID

	m.connections[playerID] = conn

	isNewPlayer := false

	if !ok {
		player = &core.Player{ID: playerID, Name: "Player" + playerID}
		m.state.Players[playerID] = player
		m.saveState()

		message := fmt.Sprintf("Player %s has joined the session.", playerID)
		m.broadcast([]byte(message))
		isNewPlayer = true
	}
	m.syncState(conn)

	if isNewPlayer {
		data, err := json.Marshal(m.state)
		if err != nil {
			fmt.Println("error afrer sync state: ", err)
			return
		}

		println("BROADCASTING....")
		m.broadcast(data)
	}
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
			m.removeConnection(pid)
			m.saveState()
			return
		}
		fmt.Printf("[%s] %s\n", pid, msg)
	}
}
