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

	service = campaign.ServiceImp{}
)

func Test_Create_Campaign(t *testing.T) {
	assert := assert.New(t)

	repositoryMock := new(internal_mock.CampaignRepositoryMock)
	repositoryMock.On("Create", mock.Anything).Return(nil)
	service.Repository = repositoryMock

	id, err := service.Create(newCampaign)

	assert.NotNil(id)
	assert.Nil(err)
}

func Test_Create_ValidateDomainError(t *testing.T) {
	assert := assert.New(t)
	repositoryMock := new(internal_mock.CampaignRepositoryMock)
	repositoryMock.On("Create", mock.Anything).Return(errors.New("error to save on database"))
	service.Repository = repositoryMock

	_, err := service.Create(newCampaign)

	assert.False(errors.Is(nil, err))
}

func Test_Create_SaveCampaign(t *testing.T) {
	repositoryMock := new(internal_mock.CampaignRepositoryMock)
	repositoryMock.On("Create", mock.MatchedBy(func(campaign *campaign.Campaign) bool {
		if campaign.Name != newCampaign.Name ||
			campaign.Content != newCampaign.Content ||
			len(campaign.Contacts) != len(newCampaign.Emails) {
			return false
		}
		return true
	})).Return(nil)
	service.Repository = repositoryMock

	service.Create(newCampaign)

	repositoryMock.AssertExpectations(t)
}

func Test_Create_ValidateRepositorySave(t *testing.T) {
	assert := assert.New(t)
	repositoryMock := new(internal_mock.CampaignRepositoryMock)
	repositoryMock.On("Create", mock.Anything).Return(errors.New("error to save on database"))
	service.Repository = repositoryMock

	_, err := service.Create(newCampaign)

	assert.True(errors.Is(internalerrors.ErrInternal, err))
}

func Test_GetByID_ReturnCampaign(t *testing.T) {
	assert := assert.New(t)
	campaign, _ := campaign.NewCampaign(newCampaign.Name, newCampaign.Content, newCampaign.Emails, newCampaign.CreatedBy)
	repositoryMock := new(internal_mock.CampaignRepositoryMock)
	repositoryMock.On("GetByID", mock.MatchedBy(func(id string) bool {
		return id == campaign.ID
	})).Return(campaign, nil)
	service.Repository = repositoryMock

	campaignReturned, _ := service.GetByID(campaign.ID)

	assert.Equal(campaign.ID, campaignReturned.ID)
	assert.Equal(campaign.Name, campaignReturned.Name)
	assert.Equal(campaign.Content, campaignReturned.Content)
	assert.Equal(campaign.Status, campaignReturned.Status)
	assert.Equal(campaign.CreatedBy, campaignReturned.CreatedBy)
}

func Test_GetByID_ReturnReturnErrorSomethingWrongExist(t *testing.T) {
	assert := assert.New(t)
	campaign, _ := campaign.NewCampaign(newCampaign.Name, newCampaign.Content, newCampaign.Emails, newCampaign.CreatedBy)
	repositoryMock := new(internal_mock.CampaignRepositoryMock)
	repositoryMock.On("GetByID", mock.Anything).Return(nil, errors.New("Something wrong"))
	service.Repository = repositoryMock

	_, err := service.GetByID(campaign.ID)

	assert.Equal(internalerrors.ProcessErrorToReturn(err).Error(), err.Error())
}

func Test_Delete_ReturnRecordNotFound_when_campaign_does_not_exist(t *testing.T) {
	assert := assert.New(t)
	campaignIDInvalid := "ivalid_id"
	repositoryMock := new(internal_mock.CampaignRepositoryMock)
	repositoryMock.On("GetByID", mock.Anything).Return(nil, gorm.ErrRecordNotFound)
	service.Repository = repositoryMock

	err := service.Delete(campaignIDInvalid)

	assert.Equal(err.Error(), gorm.ErrRecordNotFound.Error())

}

func Test_Delete_ReturnStatusInvalid_when_campaign_has_status_not_equals_pending(t *testing.T) {
	assert := assert.New(t)
	campaign := &campaign.Campaign{ID: "1", Status: campaign.Started}
	repositoryMock := new(internal_mock.CampaignRepositoryMock)
	repositoryMock.On("GetByID", mock.Anything).Return(campaign, nil)
	service.Repository = repositoryMock

	err := service.Delete(campaign.ID)

	assert.Equal("Campaign status invalid!", err.Error())
}

func Test_Delete_ReturnInternalError_when_delete_has_problem(t *testing.T) {
	assert := assert.New(t)
	campaignFound, _ := campaign.NewCampaign("Teste 1", "body !!!!", []string{"teste@teste.com.br"}, newCampaign.CreatedBy)
	repositoryMock := new(internal_mock.CampaignRepositoryMock)
	repositoryMock.On("GetByID", mock.Anything).Return(campaignFound, nil)
	repositoryMock.On("Delete", mock.MatchedBy(func(campaign *campaign.Campaign) bool {
		return campaignFound == campaign
	})).Return(errors.New("error to delete campaign"))
	service.Repository = repositoryMock

	err := service.Delete(campaignFound.ID)

	assert.Equal(internalerrors.ErrInternal.Error(), err.Error())
}

func Test_Delete_ReturnNil_when_delete_has_success(t *testing.T) {
	assert := assert.New(t)
	campaignFound, _ := campaign.NewCampaign("Teste 1", "body !!!!", []string{"teste@teste.com.br"}, newCampaign.CreatedBy)
	repositoryMock := new(internal_mock.CampaignRepositoryMock)
	repositoryMock.On("GetByID", mock.Anything).Return(campaignFound, nil)
	repositoryMock.On("Delete", mock.MatchedBy(func(campaign *campaign.Campaign) bool {
		return campaignFound == campaign
	})).Return(nil)
	service.Repository = repositoryMock

	err := service.Delete(campaignFound.ID)

	assert.Nil(err)
}

func Test_Start_ReturnRecordNotFound_when_campaign_does_not_exist(t *testing.T) {
	assert := assert.New(t)
	campaignIdInvalid := "invalid"
	repositoryMock := new(internal_mock.CampaignRepositoryMock)
	repositoryMock.On("GetByID", mock.Anything).Return(nil, gorm.ErrRecordNotFound)
	service.Repository = repositoryMock

	err := service.Start(campaignIdInvalid)

	assert.Equal(err.Error(), gorm.ErrRecordNotFound.Error())
}

func Test_Start_ReturnStatusInvalid_when_campaign_has_status_not_equals_pending(t *testing.T) {
	assert := assert.New(t)
	campaign := &campaign.Campaign{ID: "1", Status: campaign.Started}
	repositoryMock := new(internal_mock.CampaignRepositoryMock)
	repositoryMock.On("GetByID", mock.Anything).Return(campaign, nil)
	service.Repository = repositoryMock

	err := service.Start(campaign.ID)

	assert.Equal("Campaign status invalid", err.Error())
}

func Test_Start_should_send_mail(t *testing.T) {
	assert := assert.New(t)
	campaignSaved := &campaign.Campaign{ID: "1", Status: campaign.Pending}
	repositoryMock := new(internal_mock.CampaignRepositoryMock)
	repositoryMock.On("GetByID", mock.Anything).Return(campaignSaved, nil)
	service.Repository = repositoryMock
	emailWasSent := false

	//mock da funcção sendEmail
	sendMail := func(campaign *campaign.Campaign) error {
		if campaign.ID == campaignSaved.ID {
			emailWasSent = true
		}
		return nil
	}
	service.SendMail = sendMail
	service.Start(campaignSaved.ID)
	assert.True(emailWasSent)
}

func Test_Start_ReturnError_when_func_SendMail_fail(t *testing.T) {
	assert := assert.New(t)
	campaignSaved := &campaign.Campaign{ID: "1", Status: campaign.Pending}
	repositoryMock := new(internal_mock.CampaignRepositoryMock)
	repositoryMock.On("GetByID", mock.Anything).Return(campaignSaved, nil)
	service.Repository = repositoryMock

	sendMail := func(campaign *campaign.Campaign) error {
		return errors.New("error to send mail")
	}

	service.SendMail = sendMail

	err := service.Start(campaignSaved.ID)

	assert.Equal(internalerrors.ErrInternal.Error(), err.Error())
}

func Test_Start_ReturnNil_when_update_to_done(t *testing.T) {
	assert := assert.New(t)
	campaignSaved := &campaign.Campaign{ID: "1", Status: campaign.Pending}
	repositoryMock := new(internal_mock.CampaignRepositoryMock)
	repositoryMock.On("GetByID", mock.Anything).Return(campaignSaved, nil)
	repositoryMock.On("Update", mock.MatchedBy(func(campaignToUpdate *campaign.Campaign) bool {
		return campaignSaved.ID == campaignToUpdate.ID && campaignToUpdate.Status == campaign.Done
	})).Return(nil)
	service.Repository = repositoryMock
	sendMail := func(campaign *campaign.Campaign) error {
		return nil
	}

	service.SendMail = sendMail

	service.Start(campaignSaved.ID)

	assert.Equal(campaign.Done, campaignSaved.Status)
}
