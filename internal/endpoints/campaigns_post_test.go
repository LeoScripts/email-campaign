package endpoints

import (
	"bytes"
	"email-campaign/internal/contract"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// service mocado
type serviceMock struct {
	mock.Mock
}

func (r *serviceMock) Create(campaign contract.NewCampaign) (string, error) {
	args := r.Called(campaign)
	return args.String(0), args.Error(1)
}

func (r *serviceMock) GetByID(id string) (*contract.NewCampaignResponse, error) {
	// args := r.Called(campaign)
	// return args.String(0), args.Error(1)
	return &contract.NewCampaignResponse{}, nil
}

func (r *serviceMock) Get() (*[]contract.NewCampaignResponse, error) {
	// args := r.Called(campaign)
	// return args.String(0), args.Error(1)
	return &[]contract.NewCampaignResponse{}, nil
}

// ------------

func test_campaignsPost_should_save_new(t *testing.T) {
	assert := assert.New(t)
	body := contract.NewCampaign{
		Name:    "testeeeeeee",
		Content: "Hi enveryone",
		Emails:  []string{"email@mail.com"},
	}
	service := new(serviceMock)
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

	_, status, err := handler.CampaignPost(rr, req)

	assert.Equal(http.StatusCreated, status)
	assert.Nil(err)
}
