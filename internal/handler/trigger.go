package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"pg-notify-poc/internal/model"
)

func (h *Handler) trigger(w http.ResponseWriter, r *http.Request) {
	channel := chi.URLParam(r, "channel")

	var payload map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		payload = map[string]interface{}{
			"message":   "Manual trigger",
			"timestamp": time.Now(),
			"channel":   channel,
		}
	}

	// Send via PostgreSQL NOTIFY
	if err := h.deps.NotificationService.Trigger(r.Context(), channel, payload); err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Also broadcast directly to connected clients
	notification := model.Notification{
		Event:     "manual_trigger",
		Table:     channel,
		Data:      payload,
		Timestamp: time.Now(),
	}
	h.deps.Hub.Broadcast(notification)

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"status":  "sent",
		"channel": channel,
		"payload": payload,
		"methods": []string{"pg_notify", "direct_broadcast"},
	})
}