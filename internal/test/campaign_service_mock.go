package test

import (
	"email-campaign/internal/contract"

	"github.com/stretchr/testify/mock"
)

// service mocado
type CampaignServiceMock struct {
	mock.Mock
}

func (r *CampaignServiceMock) Create(campaign contract.NewCampaign) (string, error) {
	args := r.Called(campaign)
	return args.String(0), args.Error(1)
}

func (r *CampaignServiceMock) GetByID(id string) (*contract.NewCampaignResponse, error) {
	args := r.Called(id)
	return args.Get(0).(*contract.NewCampaignResponse), args.Error(1)
}

func (r *CampaignServiceMock) Get() (*[]contract.NewCampaignResponse, error) {
	// args := r.Called(campaign)
	// return args.String(0), args.Error(1)
	return &[]contract.NewCampaignResponse{}, nil
}

func (r *CampaignServiceMock) Cancel(id string) error {
	return nil
}

func (r *CampaignServiceMock) Delete(id string) error {
	return nil
}
