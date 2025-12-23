package database

import (
	"email-campaign/internal/domain/campaign"

	"gorm.io/gorm"
)

type CampaignRepository struct {
	DB *gorm.DB
}

func (c *CampaignRepository) Create(campaign *campaign.Campaign) error {
	tx := c.DB.Create(campaign) // o tx e o que valida se nossa requisição deu ou não certo
	return tx.Error
}

func (c *CampaignRepository) Update(campaign *campaign.Campaign) error {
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

	// quantidade de contatos da campanha
	// Preload - não e perfomatico
	// pois vai buscar todos os emais - e recomendado não usar
	tx := c.DB.Preload("Contacts").First(&selectedCampaign, "id = ?", id) //para mais paramentros "id = ? and name = ?"
	return &selectedCampaign, tx.Error
}

func (c *CampaignRepository) Delete(campaign *campaign.Campaign) error {

	// não performatico
	// se der erro algumas nao serao deletados
	// for i, _ := range campaign.Contacts {
	// 	c.DB.Delete(campaign.Contacts[i])
	// }

	tx := c.DB.Select("Contacts").Delete(campaign) //ele pega a primaryKey da struct e deleta , mas antes deleta os relacionamentos
	return tx.Error
}

func (c *CampaignRepository) GetCampaignsToBeSent() ([]campaign.Campaign, error) {
	var campaigns []campaign.Campaign
	//consulta sql : select now() - updated_on, date_part('minute', now()::timestamp - updated_on::timestamp), * from campaigns = pega em numero absoluto e nao em horas
	tx := c.DB.Preload("Contacts").Find(&campaigns, "status = ? and date_part('minute', now()::timestamp - updated_on::timestamp) >= ?", campaign.Started, 1) // ex; 1 = 1 minuto  - em produção colocar 20, 30 minutos e etc....
	return campaigns, tx.Error
}
