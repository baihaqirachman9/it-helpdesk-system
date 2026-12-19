package handler

import (
	"encoding/json"
	"net/http"

	"github.com/baihaqirachman9/helpdesk-backend/internal/domain"
	"github.com/baihaqirachman9/helpdesk-backend/internal/middleware"
	"github.com/baihaqirachman9/helpdesk-backend/internal/usecase"
)

type TicketHandler struct {
	uc *usecase.TicketUsecase
}

func NewTicketHandler(uc *usecase.TicketUsecase) *TicketHandler {
	return &TicketHandler{uc: uc}
}

func (h *TicketHandler) HandleTickets(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userID, okID := r.Context().Value(middleware.UserIDKey).(int64)
	role, okRole := r.Context().Value(middleware.RoleKey).(string)
	if !okID || !okRole {
		http.Error(w, "Identitas sesi tidak valid", http.StatusUnauthorized)
		return
	}

	switch r.Method {
	case http.MethodGet:
		tickets, err := h.uc.ListTickets(r.Context(), userID, role)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(tickets)

	case http.MethodPost:
		var req domain.CreateTicketRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Format JSON tidak valid", http.StatusBadRequest)
			return
		}

		req.UserID = userID
		
		ticket, err := h.uc.CreateTicket(r.Context(), req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(ticket)

	default:
		http.Error(w, "Metode HTTP tidak diizinkan", http.StatusMethodNotAllowed)
	}
}