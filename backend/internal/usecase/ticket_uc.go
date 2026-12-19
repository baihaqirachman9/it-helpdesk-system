package usecase

import (
	"context"
	"errors"

	"github.com/baihaqirachman9/helpdesk-backend/internal/domain"
	"github.com/baihaqirachman9/helpdesk-backend/internal/repository"
)

type TicketUsecase struct {
	repo *repository.TicketRepository
}

func NewTicketUsecase(repo *repository.TicketRepository) *TicketUsecase {
	return &TicketUsecase{repo: repo}
}

func (u *TicketUsecase) CreateTicket(ctx context.Context, req domain.CreateTicketRequest) (*domain.Ticket, error) {
	if req.Subject == "" || req.Description == "" {
		return nil, errors.New("judul dan deskripsi keluhan wajib diisi")
	}
	if req.Priority == "" {
		req.Priority = "low"
	}
	return u.repo.CreateTicketAtomic(ctx, req)
}

func (u *TicketUsecase) ListTickets(ctx context.Context, userID int64, role string) ([]domain.Ticket, error) {
	// Karyawan biasa hanya boleh melihat tiket yang ia buat sendiri
	if role == "employee" {
		return u.repo.GetTicketsByUserID(ctx, userID)
	}
	// Agent dan Admin boleh melihat seluruh antrean tiket
	return u.repo.GetAllTickets(ctx)
}