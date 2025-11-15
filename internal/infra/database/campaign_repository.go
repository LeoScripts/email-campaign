package database

import (
	"email-campaign/internal/domain/campaign"
)

type CampaignRepository struct {
	campaigns []campaign.Campaign
}

func (c *CampaignRepository) Save(campaign *campaign.Campaign) error {
	c.campaigns = append(c.campaigns, *campaign)
	return nil
}

func (c *CampaignRepository) Get() ([]campaign.Campaign, error) {
	return c.campaigns, nil
}

func (c *CampaignRepository) GetByID(id string) (*campaign.Campaign, error) {
	var selectdCampaign campaign.Campaign
	for _, c := range c.campaigns {
		if c.ID == id {
			selectdCampaign.ID = c.ID
			selectdCampaign.Name = c.Name
			selectdCampaign.Content = c.Content
			selectdCampaign.Status = c.Status
		}
	}
	return &selectdCampaign, nil
}
