package campaign

type Repository interface {
	Create(campaign *Campaign) error
	Get() ([]Campaign, error)
	GetByID(string) (*Campaign, error)
	Update(campaign *Campaign) error
	Delete(campaign *Campaign) error
	GetCampaignsToBeSent() ([]Campaign, error)
}
