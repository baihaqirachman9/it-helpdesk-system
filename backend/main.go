package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/baihaqirachman9/helpdesk-backend/internal/handler"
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

	ticketRepo := repository.NewTicketRepository(dbPool)
	ticketUC := usecase.NewTicketUsecase(ticketRepo)
	ticketHandler := handler.NewTicketHandler(ticketUC)

	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/tickets", ticketHandler.HandleTickets)

	c := cors.New(cors.Options{
		AllowedOrigins: []string{"http://localhost:3000"},
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE"},
		AllowedHeaders: []string{"Content-Type", "Authorization"},
	})

	fmt.Println("Server Backend Helpdesk berjalan di http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", c.Handler(mux)))
}