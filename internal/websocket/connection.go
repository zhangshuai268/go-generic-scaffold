package websocket

import (
	"encoding/json"
	"sync"

	"github.com/gorilla/websocket"
)

type Connection struct {
	ID         uint64
	Conn       *websocket.Conn
	DeviceCode string
	RemoteAddr string
	manager    *Manager
	writeMu    sync.Mutex
}

func (c *Connection) WriteMessage(messageType int, data []byte) error {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	return c.Conn.WriteMessage(messageType, data)
}

func (c *Connection) WriteJSON(v interface{}) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return c.WriteMessage(websocket.TextMessage, data)
}

func (c *Connection) Close() {
	_ = c.Conn.Close()
}
