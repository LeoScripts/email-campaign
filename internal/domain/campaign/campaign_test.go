package campaign

import (
	"testing"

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
