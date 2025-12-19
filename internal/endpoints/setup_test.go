package endpoints

import (
	"context"
	"email-campaign/internal/test/mock_internal"
	"net/http"
	"net/http/httptest"

	"github.com/go-chi/chi"
)

var (
	service *mock_internal.CampaignServiceMock
	handler = Handler{}
)

func setup() {
	service = new(mock_internal.CampaignServiceMock)
	handler.CampaignService = service
}

func newReqAndRecord(method, url string) (*http.Request, *httptest.ResponseRecorder) {
	req, _ := http.NewRequest("PATCH", "/", nil)
	// sem a função add Paramenter
	// chiContext := chi.NewRouteContext()
	// chiContext.URLParams.Add("id", campaignId)
	// req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, chiContext))
	rr := httptest.NewRecorder()

	return req, rr
}

func addParameter(req *http.Request, keyParameter, valueParameter string) *http.Request {
	chiContext := chi.NewRouteContext()
	// chiContext.URLParams.Add("id", campaignId) // ex: simples
	chiContext.URLParams.Add(keyParameter, valueParameter)
	return req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, chiContext))
}
