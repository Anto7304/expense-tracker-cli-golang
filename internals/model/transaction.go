package model

import "time"

type Transaction struct {
	ID          int       `json:"id"`
	Type        string    `json:"type"`//expense,income
	Amount      float64   `json:"amount"`
	Category    string    `json:"category"`//food
	Description string    `json:"description"`
	Date        string    `json:"date"`
	CreatedAt   time.Time `json:"created_at"`
}
