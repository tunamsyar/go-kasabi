package api

import (
	"net/http"

	"go-kasabi/internal/core"
	"go-kasabi/internal/session"
	"go-kasabi/internal/store"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

var manager = session.NewManager(store.NewRedisStore())

func HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		http.Error(w, "Failed to upgrade", http.StatusInternalServerError)
		return
	}
	playerID := r.URL.Query().Get("player_id")
	if playerID == "" {
		http.Error(w, "Missing player_id", http.StatusBadRequest)
		return
	}
	ws := core.NewWSConnection(conn)
	manager.StartSession(playerID, ws)
}
