package main

import (
	"email-campaign/internal/domain/campaign"
	"email-campaign/internal/endpoints"
	"email-campaign/internal/infra/database"
	"email-campaign/internal/infra/database/mail"
	"log"
	"net/http"

	"github.com/go-chi/chi"
	"github.com/go-chi/chi/middleware"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	r := chi.NewRouter()

	// middlewares indecado pelo chi
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	db := database.NewPostgres() //instanciando nosso banco
	campaignService := campaign.ServiceImp{
		Repository: &database.CampaignRepository{DB: db}, // injetando no repositorio
		SendMail:   mail.SendMail,
	}

	handler := endpoints.Handler{
		CampaignService: &campaignService,
	}

	r.Get("/ping", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("pong"))
	})

	r.Route("/campaigns", func(r chi.Router) {
		r.Use(endpoints.Auth) // midleware de authentication
		r.Post("/", endpoints.HandlerError(handler.CampaignPost))
		r.Get("/", endpoints.HandlerError(handler.CampaignGet))
		r.Get("/{id}", endpoints.HandlerError(handler.CampaignGetByID))
		r.Delete("/delete/{id}", endpoints.HandlerError(handler.CampaignDelete))
		r.Patch("/start/{id}", endpoints.HandlerError(handler.CampaignStart))
	})

	if err := http.ListenAndServe(":7777", r); err != nil {
		log.Fatalf("fail server run: %v", err)
	}
}
