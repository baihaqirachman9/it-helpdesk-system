package domain

import "time"

type Ticket struct {
	ID           int64     `json:"id"`
	TicketNumber string    `json:"ticket_number"`
	UserID       int64     `json:"user_id"`
	CategoryID   int64     `json:"category_id"`
	Subject      string    `json:"subject"`
	Description  string    `json:"description"`
	Priority     string    `json:"priority"`
	Status       string    `json:"status"`
	SLADeadline  time.Time `json:"sla_deadline"`
	CreatedAt    time.Time `json:"created_at"`
}

type CreateTicketRequest struct {
	UserID      int64  `json:"user_id"`
	CategoryID  int64  `json:"category_id"`
	Subject     string `json:"subject"`
	Description string `json:"description"`
	Priority    string `json:"priority"`
}
