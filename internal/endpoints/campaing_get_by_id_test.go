package endpoints

import (
	"email-campaign/internal/domain/campaign"
	internalMock "email-campaign/internal/test/mock_internal"
	"errors"
	"net/http"
	"net/http/httptest"

	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func Test_CampaignsGetByID_should_return_campaign(t *testing.T) {
	assert := assert.New(t)
	campaignDomain := campaign.NewCampaignResponse{
		ID:      "345",
		Name:    "Test",
		Content: "aoooooo ze da manga",
		Status:  "Pending",
	}
	service := new(internalMock.CampaignServiceMock)
	service.On("GetByID", mock.Anything).Return(&campaignDomain, nil)
	handler := Handler{CampaignService: service}
	req, _ := http.NewRequest("GET", "/", nil)
	rr := httptest.NewRecorder()

	response, status, _ := handler.CampaignGetByID(rr, req)

	assert.Equal(http.StatusOK, status)
	assert.Equal(campaignDomain.ID, response.(*campaign.NewCampaignResponse).ID)
	assert.Equal(campaignDomain.Name, response.(*campaign.NewCampaignResponse).Name)
}

func Test_CampaignsGetByID_should_return_error_when_something_wrong(t *testing.T) {
	assert := assert.New(t)
	service := new(internalMock.CampaignServiceMock)
	errExpected := errors.New("something wrong")
	service.On("GetByID", mock.Anything).Return((*campaign.NewCampaignResponse)(nil), errExpected)
	handler := Handler{CampaignService: service}
	req, _ := http.NewRequest("GET", "/", nil)
	rr := httptest.NewRecorder()

	_, _, err := handler.CampaignGetByID(rr, req)

	assert.Equal(errExpected.Error(), err.Error())
}
