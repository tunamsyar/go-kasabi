package core

import "github.com/gorilla/websocket"

type WSConnection struct {
	Conn *websocket.Conn
}

func NewWSConnection(conn *websocket.Conn) *WSConnection {
	return &WSConnection{Conn: conn}
}

func (ws *WSConnection) Send(msg []byte) error {
	return ws.Conn.WriteMessage(websocket.TextMessage, msg)
}

func (ws *WSConnection) Receive() ([]byte, error) {
	_, msg, err := ws.Conn.ReadMessage()
	return msg, err
}

func (ws *WSConnection) Close() error {
	return ws.Conn.Close()
}
