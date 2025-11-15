package campaign

import (
	"testing"
	"time"

	"github.com/jaswdr/faker"
	"github.com/stretchr/testify/assert"
)

var (
	name     = "Campaign X"
	content  = "Body content"
	contacts = []string{"email1@mail.com", "email2@mail.com"}
	fake     = faker.New()
)

func Test_NewCampaign_Create(t *testing.T) {
	assert := assert.New(t)

	campaign, _ := NewCampaign(name, content, contacts)

	assert.Equal(campaign.Name, "Campaign X")
	assert.Equal(campaign.Content, "Body content")
	assert.Equal(len(campaign.Contacts), len(contacts))
}

func Test_NewCampaign_ID_Is_NotNill(t *testing.T) {
	assert := assert.New(t)

	campaign, _ := NewCampaign(name, content, contacts)

	assert.NotNil(campaign.ID)
}

func Test_NewCampaign_CreatedOn_MusTBeNow(t *testing.T) {
	assert := assert.New(t)
	now := time.Now().Add(-time.Minute) //para validar hora de criação

	campaign, _ := NewCampaign(name, content, contacts)

	assert.Greater(campaign.CreatedOn, now) //verificando se a hora de agora e maior
}

func Test_NewCampaign_CreatedOn_MusTValidateNameMin(t *testing.T) {
	assert := assert.New(t)

	_, err := NewCampaign("", content, contacts)

	assert.Equal("name is required with min: 5", err.Error())
}

func Test_NewCampaign_CreatedOn_MusTValidateNameMax(t *testing.T) {
	assert := assert.New(t)

	_, err := NewCampaign(fake.Lorem().Text(25), content, contacts)

	assert.Equal("name is required with max: 24", err.Error())
}

func Test_NewCampaign_CreatedOn_MusTValidateContentMin(t *testing.T) {
	assert := assert.New(t)

	_, err := NewCampaign(name, "", contacts)

	assert.Equal("content is required with min: 5", err.Error())
}

func Test_NewCampaign_CreatedOn_MusTValidateContentMax(t *testing.T) {
	assert := assert.New(t)

	_, err := NewCampaign(name, fake.Lorem().Text(1040), contacts)

	assert.Equal("content is required with max: 1024", err.Error())
}

func Test_NewCampaign_CreatedOn_MusTValidateContactsMin(t *testing.T) {
	assert := assert.New(t)

	_, err := NewCampaign(name, content, []string{})

	assert.Equal("contacts is required with min: 1", err.Error())
}

func Test_NewCampaign_CreatedOn_MusTValidateContact(t *testing.T) {
	assert := assert.New(t)

	_, err := NewCampaign(name, content, []string{"email_invalid"})

	assert.Equal("email is invalid", err.Error())
}

func Test_NewCampaign_CreatedOn_MusTStatusStartWithPending(t *testing.T) {
	assert := assert.New(t)

	campaign, _ := NewCampaign(name, content, []string{"email1@mail.com"})

	assert.Equal(Pending, campaign.Status)
}

// func test_GetCampaign_by_id(t *testing.T){
// 	assert := assert.New(t)

// 	id:
// }
