package endpoints

import (
	"bytes"
	"context"
	"email-campaign/internal/test/mock_internal"
	"encoding/json"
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

func newHttpTest(method, url string, body any) (*http.Request, *httptest.ResponseRecorder) {
	var buf bytes.Buffer
	if body != nil {
		json.NewEncoder(&buf).Encode(body)
	}
	req, _ := http.NewRequest("PATCH", "/", &buf)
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

func addContext(req *http.Request, keyParamenter, valueParameter string) *http.Request {
	ctx := context.WithValue(req.Context(), keyParamenter, valueParameter)
	return req.WithContext(ctx)
}
