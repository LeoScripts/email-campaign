package campaign

import (
	internalerrors "email-campaign/internal/internal-errors"
	"time"

	"github.com/rs/xid"
)

const (
	Pending  = "Pending"
	Started  = "Started"
	Done     = "Done"
	Canceled = "Canceled"
	Deleted  = "Deleted"
	Fail     = "Fail"
)

type Contact struct {
	ID         string `gorm:"size:50"`
	Email      string `validate:"email" gorm:"size:100"`
	CampaignID string `gorm:"size:50"`
}

type Campaign struct {
	ID        string    `validate:"required" gorm:"size:50"`
	Name      string    `validate:"min=5,max=24" gorm:"size:100"`
	CreatedOn time.Time `validate:"required"`
	Content   string    `validate:"min=5,max=1024" gorm:"size:1024"`
	Contacts  []Contact `validate:"min=1,dive"` //"dive" e para validar um struc dentro de outra
	Status    string    `gorm:"size:20"`
	CreatedBy string    `validate:"email" gorm:"size:50"`
}

func (c *Campaign) Done() {
	c.Status = Done
}

func (c *Campaign) Cancel() {
	c.Status = Canceled
}

func (c *Campaign) Delete() {
	c.Status = Deleted
}

// TODO : unit tests
func (c *Campaign) Started() {
	c.Status = Started
}

// TODO : unit tests
func (c *Campaign) Fail() {
	c.Status = Fail
}

func NewCampaign(name, content string, emails []string, createdBy string) (*Campaign, error) {
	contacts := make([]Contact, len(emails))
	for i, email := range emails {
		contacts[i].ID = xid.New().String()
		contacts[i].Email = email

	}

	campaign := &Campaign{
		ID:        xid.New().String(),
		Name:      name,
		Content:   content,
		CreatedOn: time.Now(),
		Contacts:  contacts,
		Status:    Pending,
		CreatedBy: createdBy,
	}

	err := internalerrors.ValidateStruct(campaign)
	if err == nil {
		return campaign, nil
	}

	return nil, err
}
