package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/baihaqirachman9/helpdesk-backend/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TicketRepository struct {
	db *pgxpool.Pool
}

func NewTicketRepository(db *pgxpool.Pool) *TicketRepository {
	return &TicketRepository{db: db}
}

func (r *TicketRepository) CreateTicketAtomic(ctx context.Context, req domain.CreateTicketRequest) (*domain.Ticket, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var slaHours int
	err = tx.QueryRow(ctx, "SELECT sla_hours FROM categories WHERE id = $1", req.CategoryID).Scan(&slaHours)
	if err != nil {
		return nil, fmt.Errorf("kategori tidak ditemukan: %w", err)
	}

	duration := time.Duration(slaHours) * time.Hour
	if req.Priority == "critical" {
		duration = duration / 2
	}
	slaDeadline := time.Now().Add(duration)

	ticketNumber := fmt.Sprintf("TKT-%s-%04d", time.Now().Format("20060102"), time.Now().Unix()%10000)

	var ticket domain.Ticket
	queryInsert := `
		INSERT INTO tickets (ticket_number, user_id, category_id, subject, description, priority, status, sla_deadline)
		VALUES ($1, $2, $3, $4, $5, $6, 'open', $7)
		RETURNING id, ticket_number, user_id, category_id, subject, description, priority, status, sla_deadline, created_at`

	err = tx.QueryRow(ctx, queryInsert,
		ticketNumber, req.UserID, req.CategoryID, req.Subject, req.Description, req.Priority, slaDeadline,
	).Scan(
		&ticket.ID, &ticket.TicketNumber, &ticket.UserID, &ticket.CategoryID,
		&ticket.Subject, &ticket.Description, &ticket.Priority, &ticket.Status, &ticket.SLADeadline, &ticket.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("gagal menyimpan tiket: %w", err)
	}

	_, err = tx.Exec(ctx, "INSERT INTO ticket_logs (ticket_id, user_id, action) VALUES ($1, $2, $3)",
		ticket.ID, req.UserID, "Tiket dibuat oleh pengguna")
	if err != nil {
		return nil, fmt.Errorf("gagal mencatat log audit: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &ticket, nil
}

func (r *TicketRepository) GetAllTickets(ctx context.Context) ([]domain.Ticket, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, ticket_number, user_id, category_id, subject, description, priority, status, sla_deadline, created_at
		FROM tickets ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tickets []domain.Ticket
	for rows.Next() {
		var t domain.Ticket
		if err := rows.Scan(&t.ID, &t.TicketNumber, &t.UserID, &t.CategoryID, &t.Subject, &t.Description, &t.Priority, &t.Status, &t.SLADeadline, &t.CreatedAt); err != nil {
			return nil, err
		}
		tickets = append(tickets, t)
	}
	if tickets == nil {
		tickets = []domain.Ticket{}
	}
	return tickets, nil
}

func (r *TicketRepository) GetTicketsByUserID(ctx context.Context, userID int64) ([]domain.Ticket, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, ticket_number, user_id, category_id, subject, description, priority, status, sla_deadline, created_at 
		FROM tickets 
		WHERE user_id = $1 
		ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tickets []domain.Ticket
	for rows.Next() {
		var t domain.Ticket
		if err := rows.Scan(&t.ID, &t.TicketNumber, &t.UserID, &t.CategoryID, &t.Subject, &t.Description, &t.Priority, &t.Status, &t.SLADeadline, &t.CreatedAt); err != nil {
			return nil, err
		}
		tickets = append(tickets, t)
	}
	if tickets == nil {
		tickets = []domain.Ticket{}
	}
	return tickets, nil
}
