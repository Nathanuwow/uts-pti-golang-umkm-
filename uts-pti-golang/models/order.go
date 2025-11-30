package models

import (
	"time"
)

type Order struct {
	ID           uint      `json:"id"`
	UserID       uint      `json:"user_id"`
	Total        int64     `json:"total"`
	PaymentMethod string   `json:"payment_method"`
	Address      string    `json:"address"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
}
