package endpoints

import (
	"fmt"
	"net/http"
	"testing"

	"email-campaign/internal/contract"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

var (
	createdByExpected = "teste@teste.com"
	body              = contract.NewCampaign{
		Name:    "testeeeeeee",
		Content: "Hi enveryone",
		Emails:  []string{"email@mail.com"},
	}
)

func Test_campaignsPost_should_save_new(t *testing.T) {
	setup()
	service.On("Create", mock.MatchedBy(func(request contract.NewCampaign) bool {
		if request.Name == body.Name && request.Content == body.Content && request.CreatedBy == createdByExpected {
			return true
		}
		return false
	})).Return("34xyaaaaaaa", nil)
	req, rr := newHttpTest("POST", "/", body)
	req = addContext(req, "email", createdByExpected)
	_, status, err := handler.CampaignPost(rr, req)

	assert.Equal(t, http.StatusCreated, status)
	assert.Nil(t, err)
}

func Test_CamapaignPost_shold_inform_error_when_exit(t *testing.T) {
	setup()
	service.On("Create", mock.Anything).Return("", fmt.Errorf("error"))
	handler := Handler{CampaignService: service}
	req, rr := newHttpTest("POST", "/", body)
	req = addContext(req, "email", createdByExpected)

	_, _, err := handler.CampaignPost(rr, req)
	assert.NotNil(t, err)
}
