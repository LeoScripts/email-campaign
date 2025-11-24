package database

import (
	"email-campaign/internal/domain/campaign"

	"gorm.io/gorm"
)

type CampaignRepository struct {
	DB *gorm.DB
}

func (c *CampaignRepository) Save(campaign *campaign.Campaign) error {
	// o save = se não tiver um primaryKey ele cria se existir ele atualiza
	tx := c.DB.Save(campaign) // o tx e o que valida se nossa requisição deu ou não certo
	return tx.Error
}

func (c *CampaignRepository) Get() ([]campaign.Campaign, error) {
	var campaigns []campaign.Campaign
	tx := c.DB.Find(&campaigns)
	return campaigns, tx.Error
}

func (c *CampaignRepository) GetByID(id string) (*campaign.Campaign, error) {
	var selectedCampaign campaign.Campaign
	tx := c.DB.First(&selectedCampaign, "id = ?", id) //para mais paramentros "id = ? and name = ?"
	return &selectedCampaign, tx.Error
}
