package campaign

type Repository interface {
	Save(campaign *Campaign) error
	Get() ([]Campaign, error)
	GetByID(string) (*Campaign, error)
	Delete(campaign *Campaign) error
}
