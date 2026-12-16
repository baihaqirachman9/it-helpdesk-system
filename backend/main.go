package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/baihaqirachman9/helpdesk-backend/internal/handler"
	"github.com/baihaqirachman9/helpdesk-backend/internal/middleware"
	"github.com/baihaqirachman9/helpdesk-backend/internal/repository"
	"github.com/baihaqirachman9/helpdesk-backend/internal/usecase"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/cors"
)

func main() {
	dbURL := "postgres://admin_helpdesk:rahasia_password_123@localhost:5432/helpdesk_enterprise"
	dbPool, err := pgxpool.New(context.Background(), dbURL)
	if err != nil {
		log.Fatalf("Gagal terhubung ke database: %v", err)
	}
	defer dbPool.Close()

	// Inisialisasi Ticket
	ticketRepo := repository.NewTicketRepository(dbPool)
	ticketUC := usecase.NewTicketUsecase(ticketRepo)
	ticketHandler := handler.NewTicketHandler(ticketUC)

	// Inisialisasi Auth
	userRepo := repository.NewUserRepository(dbPool)
	authUC := usecase.NewAuthUsecase(userRepo)
	authHandler := handler.NewAuthHandler(authUC)

	mux := http.NewServeMux()

	// Endpoint Publik (Tidak butuh token)
	mux.HandleFunc("/api/v1/register", authHandler.Register)
	mux.HandleFunc("/api/v1/login", authHandler.Login)

	// Endpoint Terproteksi (Wajib login / membawa JWT Token)
	mux.HandleFunc("/api/v1/tickets", middleware.AuthMiddleware(ticketHandler.HandleTickets))

	// Contoh Endpoint RBAC (Hanya untuk agent & admin)
	mux.HandleFunc("/api/v1/admin/stats", middleware.RequireRole([]string{"agent", "admin"}, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"message": "Selamat datang di panel khusus Teknisi & Admin!"}`))
	}))

	c := cors.New(cors.Options{
		AllowedOrigins: []string{"http://localhost:3000"},
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE"},
		AllowedHeaders: []string{"Content-Type", "Authorization"},
	})

	fmt.Println("Server Backend Helpdesk berjalan di http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", c.Handler(mux)))
}
