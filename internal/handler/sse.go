package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"pg-notify-poc/internal/hub"
	"pg-notify-poc/internal/model"
)

func (h *Handler) sse(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
		return
	}

	// Set SSE headers
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Headers", "Cache-Control")

	// Get or generate client ID
	clientID := r.URL.Query().Get("client_id")
	if clientID == "" {
		clientID = fmt.Sprintf("client-%d", time.Now().UnixNano())
	}

	// Create client
	client := &hub.Client{
		ID:      clientID,
		Channel: make(chan model.Notification, 10),
	}

	// Register with hub
	h.deps.Hub.Register(client)
	defer h.deps.Hub.Unregister(client.ID)

	// Send connection confirmation
	connData := mustJSON(map[string]string{
		"client_id": clientID,
		"status":    "connected",
	})
	fmt.Fprintf(w, "event: connected\ndata: %s\n\n", connData)
	flusher.Flush()

	// Handle client disconnect via context
	ctx := r.Context()

	// Heartbeat ticker
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return

		case <-ticker.C:
			// Send heartbeat
			fmt.Fprintf(w, ": heartbeat\n\n")
			flusher.Flush()

		case notification, ok := <-client.Channel:
			if !ok {
				return
			}

			data, err := json.Marshal(notification)
			if err != nil {
				continue
			}

			// Send SSE event
			fmt.Fprintf(w, "event: %s\ndata: %s\n\n", notification.Event, string(data))
			flusher.Flush()
		}
	}
}

func mustJSON(v interface{}) string {
	b, _ := json.Marshal(v)
	return string(b)
}