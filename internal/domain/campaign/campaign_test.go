package campaign

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func Test_NewCampaign_Create(t *testing.T) {
	assert := assert.New(t)
	name := "Campaign X"
	content := "Body"
	contacts := []string{"email1@mail.com", "email2@mail.com"}

	campaign := NewCampaign(name, content, contacts)

	assert.Equal(campaign.Name, "Campaign X")
	assert.Equal(campaign.Content, "Body")
	assert.Equal(len(campaign.Contacts), len(contacts))
}

func Test_NewCampaign_ID_Is_NotNill(t *testing.T) {
	assert := assert.New(t)
	name := "Campaign X"
	content := "Body"
	contacts := []string{"email1@mail.com", "email2@mail.com"}

	campaign := NewCampaign(name, content, contacts)

	assert.NotNil(campaign.ID)
}

func Test_NewCampaign_CreatedOn_Is_NotNill(t *testing.T) {
	assert := assert.New(t)
	name := "Campaign X"
	content := "Body"
	contacts := []string{"email1@mail.com", "email2@mail.com"}
	now := time.Now().Add(-time.Minute) //para validar hora de criação

	campaign := NewCampaign(name, content, contacts)

	assert.Greater(campaign.CreatedOn, now) //verificando se a hora de agora e maior
}
