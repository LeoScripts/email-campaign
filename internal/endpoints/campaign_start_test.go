package endpoints

import (
	"email-campaign/internal/test/mock_internal"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func Test_CampaignsStart_200(t *testing.T) {
	setup()
	assert := assert.New(t)
	campaignId := "xpto"
	service.On("Start", mock.MatchedBy(func(id string) bool {
		return id == campaignId
	})).Return(nil)
	req, rr := newReqAndRecord("PATCH", "/")
	req = addParameter(req, "id", campaignId)
	_, status, err := handler.CampaignStart(rr, req)

	assert.Equal(200, status)
	assert.Nil(err)
}

func Test_CampaignStart_Errr(t *testing.T) {
	assert := assert.New(t)
	service := new(mock_internal.CampaignServiceMock)
	errExpected := errors.New("something wrong")
	service.On("Start", mock.Anything).Return(errExpected)
	handler := Handler{CampaignService: service}
	req, _ := http.NewRequest("PATCH", "/", nil)
	rr := httptest.NewRecorder()

	_, _, err := handler.CampaignStart(rr, req)

	assert.Equal(errExpected, err)
}
