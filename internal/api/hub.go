package api

import (
	"go-kasabi/internal/session"
	"go-kasabi/internal/store"
	"sync"
)

type Hub struct {
	sessions map[string]*session.Manager
	mu       sync.RWMutex
}

func NewHub() *Hub {
	return &Hub{
		sessions: make(map[string]*session.Manager),
	}
}

func (h *Hub) GetOrCreateSession(sessionID string) *session.Manager {
	h.mu.Lock()
	defer h.mu.Unlock()

	if s, ok := h.sessions[sessionID]; ok {
		return s
	}

	newSession := session.NewManager(store.NewRedisStore(), sessionID)
	h.sessions[sessionID] = newSession
	return newSession
}

var hub = NewHub()
