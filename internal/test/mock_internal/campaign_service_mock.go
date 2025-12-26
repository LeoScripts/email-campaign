package mock_internal

import (
	"email-campaign/internal/domain/campaign"

	"github.com/stretchr/testify/mock"
)

// service mocado
type CampaignServiceMock struct {
	mock.Mock
}

func (r *CampaignServiceMock) Create(campaign campaign.NewCampaignRequest) (string, error) {
	args := r.Called(campaign)
	return args.String(0), args.Error(1)
}

func (r *CampaignServiceMock) GetByID(id string) (*campaign.NewCampaignResponse, error) {
	args := r.Called(id)
	return args.Get(0).(*campaign.NewCampaignResponse), args.Error(1)
}

func (r *CampaignServiceMock) Get() (*[]campaign.NewCampaignResponse, error) {
	// args := r.Called(campaign)
	// return args.String(0), args.Error(1)
	return &[]campaign.NewCampaignResponse{}, nil
}

func (r *CampaignServiceMock) Delete(id string) error {
	args := r.Called(id)
	return args.Error(0)
}

func (r *CampaignServiceMock) Start(id string) error {
	args := r.Called(id)
	return args.Error(0)
}
