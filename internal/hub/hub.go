package hub

import (
	"log"
	"sync"

	"pg-notify-poc/internal/model"
)

type Client struct {
	ID      string
	Channel chan model.Notification
}

type Hub struct {
	clients    map[string]*Client
	register   chan *Client
	unregister chan string
	broadcast  chan model.Notification
	mu         sync.RWMutex
}

func New() *Hub {
	return &Hub{
		clients:    make(map[string]*Client),
		register:   make(chan *Client),
		unregister: make(chan string),
		broadcast:  make(chan model.Notification),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client.ID] = client
			h.mu.Unlock()
			log.Printf("✅ Client connected: %s (total: %d)", client.ID, len(h.clients))

		case clientID := <-h.unregister:
			h.mu.Lock()
			if client, ok := h.clients[clientID]; ok {
				close(client.Channel)
				delete(h.clients, clientID)
				log.Printf("❌ Client disconnected: %s (total: %d)", clientID, len(h.clients))
			}
			h.mu.Unlock()

		case notification := <-h.broadcast:
			h.mu.RLock()
			clients := make([]*Client, 0, len(h.clients))
			for _, c := range h.clients {
				clients = append(clients, c)
			}
			h.mu.RUnlock()

			for _, client := range clients {
				select {
				case client.Channel <- notification:
				default:
					log.Printf("⚠️ Client %s channel full, dropping message", client.ID)
				}
			}
		}
	}
}

func (h *Hub) Register(client *Client) {
	h.register <- client
}

func (h *Hub) Unregister(clientID string) {
	h.unregister <- clientID
}

func (h *Hub) Broadcast(notification model.Notification) {
	h.broadcast <- notification
}

func (h *Hub) ClientCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}