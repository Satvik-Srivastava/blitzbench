package server

import (
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type Hub struct {
	clients    map[*websocket.Conn]bool
	broadcast  chan string
	register   chan *websocket.Conn
	unregister chan *websocket.Conn
	mu         sync.Mutex
}

func NewHub() *Hub {
	return &Hub{
		clients:    make(map[*websocket.Conn]bool),
		broadcast:  make(chan string, 200),
		register:   make(chan *websocket.Conn),
		unregister: make(chan *websocket.Conn),
	}
}

func (h *Hub) Run() {
	for {
		select {

		// ➕ new client
		case conn := <-h.register:
			h.mu.Lock()
			h.clients[conn] = true
			h.mu.Unlock()

		// ➖ remove client
		case conn := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[conn]; ok {
				delete(h.clients, conn)
				conn.Close()
			}
			h.mu.Unlock()

		// 📡 broadcast to all clients
		case msg := <-h.broadcast:
			h.mu.Lock()

			for conn := range h.clients {
				err := conn.WriteMessage(websocket.TextMessage, []byte(msg))
				if err != nil {
					conn.Close()
					delete(h.clients, conn)
				}
			}

			h.mu.Unlock()
		}
	}
}

func (h *Hub) Broadcast(msg string) {
	select {
	case h.broadcast <- msg:
	default:
		// avoid blocking if channel is full
	}
}

func (h *Hub) HandleWS(w http.ResponseWriter, r *http.Request) {

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	h.register <- conn

	// keep connection alive
	for {
		_, _, err := conn.ReadMessage()
		if err != nil {
			h.unregister <- conn
			break
		}
	}
}