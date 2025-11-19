package endpoints

import (
	"email-campaign/internal/contract"
	internalMock "email-campaign/internal/test"
	"net/http"
	"net/http/httptest"

	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func Test_CampaignsGetByID_should_return_campaign(t *testing.T) {
	assert := assert.New(t)
	campaign := contract.NewCampaignResponse{
		ID:      "345",
		Name:    "Test",
		Content: "aoooooo ze da manga",
		Status:  "Pending",
	}
	service := new(internalMock.CampaignServiceMock)
	service.On("GetByID", mock.Anything).Return(&campaign, nil)
	handler := Handler{CampaignService: service}
	req, _ := http.NewRequest("GET", "/", nil)
	rr := httptest.NewRecorder()

	response, status, _ := handler.CampaignGetByID(rr, req)

	assert.Equal(http.StatusOK, status)
	assert.Equal(campaign.ID, response.(*contract.NewCampaignResponse).ID)
	assert.Equal(campaign.Name, response.(*contract.NewCampaignResponse).Name)
}
