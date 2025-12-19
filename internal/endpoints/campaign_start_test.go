package endpoints

import (
	"context"
	"email-campaign/internal/test/mock_internal"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func Test_CampaignsStart_200(t *testing.T) {
	assert := assert.New(t)
	service := new(mock_internal.CampaignServiceMock)
	campaignId := "xpto" //para validar o id
	service.On("Start", mock.MatchedBy(func(id string) bool {
		return id == campaignId //para validar o id
	})).Return(nil)
	handler := Handler{CampaignService: service}
	req, _ := http.NewRequest("PATCH", "/", nil)
	chiContext := chi.NewRouteContext()                                                  //para validar o id
	chiContext.URLParams.Add("id", campaignId)                                           //para validar o id
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, chiContext)) //para validar o id
	rr := httptest.NewRecorder()
	_, status, err := handler.CampaignStart(rr, req)

	assert.Equal(200, status)
	assert.Nil(err)
}

func Test_CampaignsStart_error(t *testing.T) {
	assert := assert.New(t)
	service := new(mock_internal.CampaignServiceMock)
	service.On("Start", mock.Anything).Return(nil)
	handler := Handler{CampaignService: service}
	req, _ := http.NewRequest("PATCH", "/", nil)
	rr := httptest.NewRecorder()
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
