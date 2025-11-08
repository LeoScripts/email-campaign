package endpoints

import "email-campaign/internal/domain/campaign"

type Handler struct {
	CampaignService campaign.Service
}
