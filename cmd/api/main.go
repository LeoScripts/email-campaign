package main

import (
	"email-campaign/internal/domain/campaign"
	"email-campaign/internal/endpoints"
	"email-campaign/internal/infra/database"
	"log"
	"net/http"

	"github.com/go-chi/chi"
	"github.com/go-chi/chi/middleware"
)

func main() {
	r := chi.NewRouter()

	// middlewares indecado pelo chi
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	db := database.NewPostgres() //instanciando nosso banco
	campaignService := campaign.ServiceImp{
		Repository: &database.CampaignRepository{DB: db}, // injetando no repositorio
	}

	handler := endpoints.Handler{
		CampaignService: &campaignService,
	}

	r.Post("/campaigns", endpoints.HandlerError(handler.CampaignPost))
	r.Get("/campaigns", endpoints.HandlerError(handler.CampaignGet))
	r.Get("/campaigns/{id}", endpoints.HandlerError(handler.CampaignGetByID))
	r.Patch("/campaigns/cancel/{id}", endpoints.HandlerError(handler.CampaignCancelPatch))
	r.Delete("/campaigns/delete/{id}", endpoints.HandlerError(handler.CampaignDelete))

	if err := http.ListenAndServe(":7777", r); err != nil {
		log.Fatalf("fail server run: %v", err)
	}
}
