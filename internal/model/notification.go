package model

import "time"

type Notification struct {
	Event     string      `json:"event"`
	Table     string      `json:"table"`
	Data      interface{} `json:"data"`
	Timestamp time.Time   `json:"timestamp"`
}

type User struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

type Order struct {
	ID        int       `json:"id"`
	UserID    int       `json:"user_id"`
	Amount    float64   `json:"amount"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateUserRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type CreateOrderRequest struct {
	UserID int     `json:"user_id"`
	Amount float64 `json:"amount"`
}