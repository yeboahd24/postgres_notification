package database

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"pg-notify-poc/internal/config"
	"pg-notify-poc/internal/hub"
	"pg-notify-poc/internal/model"
)

func NewPool(ctx context.Context, cfg config.DatabaseConfig) (*pgxpool.Pool, error) {
	poolConfig, err := pgxpool.ParseConfig(cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	poolConfig.MaxConns = 10
	poolConfig.MinConns = 2
	poolConfig.MaxConnLifetime = time.Hour
	poolConfig.MaxConnIdleTime = 30 * time.Minute

	return pgxpool.NewWithConfig(ctx, poolConfig)
}

func Listen(ctx context.Context, pool *pgxpool.Pool, cfg config.DatabaseConfig, h *hub.Hub) error {
	// Create dedicated connection for listening
	connConfig, err := pgx.ParseConfig(cfg.DSN())
	if err != nil {
		return fmt.Errorf("parse config: %w", err)
	}

	listenConn, err := pgx.ConnectConfig(ctx, connConfig)
	if err != nil {
		return fmt.Errorf("create listener connection: %w", err)
	}
	defer listenConn.Close(ctx)

	// Channels to listen on
	channels := []string{"users_events", "orders_events", "system_events"}

	for _, channel := range channels {
		if _, err := listenConn.Exec(ctx, fmt.Sprintf("LISTEN %s", channel)); err != nil {
			return fmt.Errorf("listen on channel %s: %w", channel, err)
		}
		log.Printf("📡 Listening on channel: %s", channel)
	}

	// Listen for notifications
	for {
		notification, err := listenConn.WaitForNotification(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil // Graceful shutdown
			}
			log.Printf("⚠️ Notification error: %v", err)
			time.Sleep(time.Second)
			continue
		}

		var payload model.Notification
		if err := json.Unmarshal([]byte(notification.Payload), &payload); err != nil {
			// If not valid JSON, create simple notification
			payload = model.Notification{
				Event:     notification.Channel,
				Table:     notification.Channel,
				Data:      notification.Payload,
				Timestamp: time.Now(),
			}
		}

		log.Printf("📨 Received from %s: %s", notification.Channel, notification.Payload)
		h.Broadcast(payload)
	}
}