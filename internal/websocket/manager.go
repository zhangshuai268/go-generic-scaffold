package websocket

import (
	"go-web-scaffold/pkg/logger"
	"net/http"
	"sync"
	"sync/atomic"

	"github.com/gorilla/websocket"
	"github.com/julienschmidt/httprouter"
)

type Manager struct {
	mu       sync.RWMutex
	conns    map[uint64]*Connection
	counter  uint64
	logger   *logger.Logger
	upgrader websocket.Upgrader
	MessageHandler func(conn *Connection, message []byte)
}

func NewManager(log *logger.Logger) *Manager {
	return &Manager{
		conns:  make(map[uint64]*Connection),
		logger: log,
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			CheckOrigin: func(r *http.Request) bool {
				return true
			},
		},
	}
}

func (m *Manager) HandleUpgrade(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	ws, err := m.upgrader.Upgrade(w, r, nil)
	if err != nil {
		m.logger.Error("WebSocket upgrade failed: %v", err)
		return
	}

	id := atomic.AddUint64(&m.counter, 1)
	deviceCode := r.URL.Query().Get("deviceCode")

	conn := &Connection{
		ID:         id,
		Conn:       ws,
		DeviceCode: deviceCode,
		RemoteAddr: r.RemoteAddr,
		manager:    m,
	}

	m.addConn(conn)
	m.logger.Info("WebSocket connected: id=%d device=%s addr=%s", id, deviceCode, r.RemoteAddr)

	go m.readLoop(conn)
}

func (m *Manager) Broadcast(message []byte) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for _, conn := range m.conns {
		_ = conn.WriteMessage(websocket.TextMessage, message)
	}
}

func (m *Manager) SendTo(deviceCode string, message []byte) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for _, conn := range m.conns {
		if conn.DeviceCode == deviceCode {
			_ = conn.WriteMessage(websocket.TextMessage, message)
		}
	}
}

func (m *Manager) GetConnectionCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.conns)
}

func (m *Manager) addConn(conn *Connection) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.conns[conn.ID] = conn
}

func (m *Manager) removeConn(conn *Connection) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.conns, conn.ID)
	m.logger.Info("WebSocket disconnected: id=%d device=%s", conn.ID, conn.DeviceCode)
}

func (m *Manager) readLoop(conn *Connection) {
	defer func() {
		m.removeConn(conn)
		conn.Close()
	}()

	for {
		_, message, err := conn.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				m.logger.Warn("WebSocket read error: id=%d err=%v", conn.ID, err)
			}
			break
		}

		if m.MessageHandler != nil {
			m.MessageHandler(conn, message)
		}
	}
}
