package service

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"pg-notify-poc/internal/hub"
	"pg-notify-poc/internal/model"
)

type NotificationService interface {
	Trigger(ctx context.Context, channel string, payload map[string]interface{}) error
	Broadcast(notification model.Notification)
}

type notificationService struct {
	pool *pgxpool.Pool
	hub  *hub.Hub
}

func NewNotification(pool *pgxpool.Pool, h *hub.Hub) NotificationService {
	return &notificationService{
		pool: pool,
		hub:  h,
	}
}

func (s *notificationService) Trigger(ctx context.Context, channel string, payload map[string]interface{}) error {
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal payload: %w", err)
	}

	_, err = s.pool.Exec(ctx, "SELECT pg_notify($1, $2)", channel, string(payloadBytes))
	if err != nil {
		return fmt.Errorf("pg_notify: %w", err)
	}

	return nil
}

func (s *notificationService) Broadcast(notification model.Notification) {
	s.hub.Broadcast(notification)
}