package main

import (
	"email-campaign/internal/domain/campaign"
	"email-campaign/internal/infra/database"
	"email-campaign/internal/infra/database/mail"
	"log"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	db := database.NewPostgres()

	repository := database.CampaignRepository{DB: db}
	campaignService := campaign.ServiceImp{
		Repository: &repository,
		SendMail:   mail.SendMail,
	}

	for {
		campaings, err := repository.GetCampaignsToBeSent()

		if err != nil {
			println(err.Error())
		}

		println("Amount of campaings: ", len(campaings))

		for _, campaign := range campaings {
			campaignService.SendEmailAndUpdateStatus(&campaign)
			println("Campaign snet: ", campaign.ID)
		}

		time.Sleep(10 * time.Second) // em prod o ideal e acada 30 minutos ou  de
	}
}
