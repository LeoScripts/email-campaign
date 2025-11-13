package campaign

import (
	"email-campaign/internal/contract"
	internalerrors "email-campaign/internal/internal-errors"
)

type Service interface {
	Create(newCampaign contract.NewCampaign) (string, error)
}

type ServiceImp struct {
	Repository Repository
}

func (s *ServiceImp) Create(newCampaign contract.NewCampaign) (string, error) {
	campaign, err := NewCampaign(newCampaign.Name, newCampaign.Content, newCampaign.Emails)
	if err != nil {
		return "", err
	}

	err = s.Repository.Save(campaign)
	// erro de infra nunca deve ser
	// devolvido para o cliente
	// apenas uma mensagem com fizemos aqui
	if err != nil {
		return "", internalerrors.ErrInternal
	}

	return campaign.ID, nil
}
