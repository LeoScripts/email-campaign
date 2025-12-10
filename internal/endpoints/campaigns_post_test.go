package endpoints

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"email-campaign/internal/contract"
	internalMock "email-campaign/internal/test/mock_internal"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// ------------

func test_campaignsPost_should_save_new(t *testing.T) {
	assert := assert.New(t)
	body := contract.NewCampaign{
		Name:    "testeeeeeee",
		Content: "Hi enveryone",
		Emails:  []string{"email@mail.com"},
	}
	service := new(internalMock.CampaignServiceMock)
	service.On("Create", mock.MatchedBy(func(request contract.NewCampaign) bool {
		if request.Name == body.Name && request.Content == body.Content {
			return true
		}
		return false
	})).Return("34xyaaaaaaa", nil)
	handler := Handler{CampaignService: service}

	var buf bytes.Buffer
	json.NewEncoder(&buf).Encode(body)
	req, _ := http.NewRequest("POST", "/", &buf)
	rr := httptest.NewRecorder()
	ctx := context.WithValue(req.Context(), "email", "teste@test.com.br")
	req = req.WithContext(ctx)
	rr = httptest.NewRecorder()
	_, status, err := handler.CampaignPost(rr, req)

	assert.Equal(http.StatusCreated, status)
	assert.Nil(err)
}
