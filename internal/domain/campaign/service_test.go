package campaign_test

import (
	"email-campaign/internal/contract"
	"email-campaign/internal/domain/campaign"
	internalerrors "email-campaign/internal/internal-errors"
	internal_mock "email-campaign/internal/test/mock_internal"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"
)

var (
	newCampaign = contract.NewCampaign{
		Name:      "teste y",
		Content:   "Body content",
		Emails:    []string{"email1@mail.com", "email2@mail.com"},
		CreatedBy: "teste@teste.com",
	}
	repositoryMock  = new(internal_mock.CampaignRepositoryMock)
	service         = campaign.ServiceImp{}
	campaignPending = &campaign.Campaign{}
	campaignStarted = &campaign.Campaign{}
)

func setUp() {
	repositoryMock = new(internal_mock.CampaignRepositoryMock)
	service.Repository = repositoryMock
	campaignPending, _ = campaign.NewCampaign(newCampaign.Name, newCampaign.Content, newCampaign.Emails, newCampaign.CreatedBy)
	campaignStarted = &campaign.Campaign{ID: "1", Status: campaign.Started}

}

func Test_Create_Campaign(t *testing.T) {
	setUp()
	assert := assert.New(t)
	repositoryMock.On("Create", mock.Anything).Return(nil)
	id, err := service.Create(newCampaign)

	assert.NotNil(id)
	assert.Nil(err)
}

func Test_Create_ValidateDomainError(t *testing.T) {
	setUp()
	assert := assert.New(t)
	repositoryMock.On("Create", mock.Anything).Return(errors.New("error to save on database"))
	_, err := service.Create(newCampaign)

	assert.False(errors.Is(nil, err))
}

func Test_Create_SaveCampaign(t *testing.T) {
	setUp()
	repositoryMock.On("Create", mock.MatchedBy(func(campaign *campaign.Campaign) bool {
		if campaign.Name != newCampaign.Name ||
			campaign.Content != newCampaign.Content ||
			len(campaign.Contacts) != len(newCampaign.Emails) {
			return false
		}
		return true
	})).Return(nil)
	service.Create(newCampaign)

	repositoryMock.AssertExpectations(t)
}

func Test_Create_ValidateRepositorySave(t *testing.T) {
	setUp()
	assert := assert.New(t)
	repositoryMock.On("Create", mock.Anything).Return(errors.New("error to save on database"))
	_, err := service.Create(newCampaign)

	assert.True(errors.Is(internalerrors.ErrInternal, err))
}

func Test_GetByID_ReturnCampaign(t *testing.T) {
	setUp()
	assert := assert.New(t)
	repositoryMock.On("GetByID", mock.MatchedBy(func(id string) bool {
		return id == campaignPending.ID
	})).Return(campaignPending, nil)
	campaignReturned, _ := service.GetByID(campaignPending.ID)

	assert.Equal(campaignPending.ID, campaignReturned.ID)
	assert.Equal(campaignPending.Name, campaignReturned.Name)
	assert.Equal(campaignPending.Content, campaignReturned.Content)
	assert.Equal(campaignPending.Status, campaignReturned.Status)
	assert.Equal(campaignPending.CreatedBy, campaignReturned.CreatedBy)
}

func Test_GetByID_ReturnReturnErrorSomethingWrongExist(t *testing.T) {
	setUp()
	assert := assert.New(t)
	repositoryMock.On("GetByID", mock.Anything).Return(nil, errors.New("Something wrong"))
	_, err := service.GetByID(campaignPending.ID)

	assert.Equal(internalerrors.ProcessErrorToReturn(err).Error(), err.Error())
}

func Test_Delete_ReturnRecordNotFound_when_campaign_does_not_exist(t *testing.T) {
	setUp()
	assert := assert.New(t)
	repositoryMock.On("GetByID", mock.Anything).Return(nil, gorm.ErrRecordNotFound)
	err := service.Delete("ivalid_id")

	assert.Equal(err.Error(), gorm.ErrRecordNotFound.Error())

}

func Test_Delete_ReturnStatusInvalid_when_campaign_has_status_not_equals_pending(t *testing.T) {
	setUp()
	assert := assert.New(t)
	repositoryMock.On("GetByID", mock.Anything).Return(campaignStarted, nil)
	err := service.Delete(campaignStarted.ID)

	assert.Equal("Campaign status invalid!", err.Error())
}

func Test_Delete_ReturnInternalError_when_delete_has_problem(t *testing.T) {
	setUp()
	assert := assert.New(t)
	repositoryMock.On("GetByID", mock.Anything).Return(campaignPending, nil)
	repositoryMock.On("Delete", mock.MatchedBy(func(campaign *campaign.Campaign) bool {
		return campaignPending == campaign
	})).Return(errors.New("error to delete campaign"))
	err := service.Delete(campaignPending.ID)

	assert.Equal(internalerrors.ErrInternal.Error(), err.Error())
}

func Test_Delete_ReturnNil_when_delete_has_success(t *testing.T) {
	setUp()
	assert := assert.New(t)
	repositoryMock.On("GetByID", mock.Anything).Return(campaignPending, nil)
	repositoryMock.On("Delete", mock.MatchedBy(func(campaign *campaign.Campaign) bool {
		return campaignPending == campaign
	})).Return(nil)
	err := service.Delete(campaignPending.ID)

	assert.Nil(err)
}

func Test_Start_ReturnRecordNotFound_when_campaign_does_not_exist(t *testing.T) {
	setUp()
	assert := assert.New(t)
	repositoryMock.On("GetByID", mock.Anything).Return(nil, gorm.ErrRecordNotFound)
	err := service.Start("invalid")

	assert.Equal(err.Error(), gorm.ErrRecordNotFound.Error())
}

func Test_Start_ReturnStatusInvalid_when_campaign_has_status_not_equals_pending(t *testing.T) {
	setUp()
	assert := assert.New(t)
	repositoryMock.On("GetByID", mock.Anything).Return(campaignStarted, nil)
	err := service.Start(campaignStarted.ID)

	assert.Equal("Campaign status invalid", err.Error())
}

func Test_Start_should_send_mail(t *testing.T) {
	setUp()
	assert := assert.New(t)
	repositoryMock.On("GetByID", mock.Anything).Return(campaignPending, nil)
	repositoryMock.On("Update", mock.Anything).Return(nil)
	emailWasSent := false
	//mock da funcção sendEmail
	sendMail := func(campaign *campaign.Campaign) error {
		if campaign.ID == campaignPending.ID {
			emailWasSent = true
		}
		return nil
	}
	service.SendMail = sendMail
	service.Start(campaignPending.ID)

	assert.True(emailWasSent)
}

func Test_Start_ReturnError_when_func_SendMail_fail(t *testing.T) {
	setUp()
	assert := assert.New(t)
	repositoryMock.On("GetByID", mock.Anything).Return(campaignPending, nil)
	sendMail := func(campaign *campaign.Campaign) error {
		return errors.New("error to send mail")
	}
	service.SendMail = sendMail
	err := service.Start(campaignPending.ID)

	assert.Equal(internalerrors.ErrInternal.Error(), err.Error())
}

func Test_Start_ReturnNil_when_update_to_done(t *testing.T) {
	setUp()
	assert := assert.New(t)
	repositoryMock.On("GetByID", mock.Anything).Return(campaignPending, nil)
	repositoryMock.On("Update", mock.MatchedBy(func(campaignToUpdate *campaign.Campaign) bool {
		return campaignPending.ID == campaignToUpdate.ID && campaignToUpdate.Status == campaign.Done
	})).Return(nil)
	sendMail := func(campaign *campaign.Campaign) error {
		return nil
	}
	service.SendMail = sendMail
	service.Start(campaignPending.ID)

	assert.Equal(campaign.Done, campaignPending.Status)
}
