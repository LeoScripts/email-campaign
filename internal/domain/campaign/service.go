package campaign

import (
	"email-campaign/internal/contract"
	internalerrors "email-campaign/internal/internal-errors"
	"errors"
)

type Service interface {
	Create(newCampaign contract.NewCampaign) (string, error)
	Get() (*[]contract.NewCampaignResponse, error)
	GetByID(id string) (*contract.NewCampaignResponse, error)
	Delete(id string) error
	Start(id string) error
}

type ServiceImp struct {
	Repository Repository
	//facilita nos testes
	SendMail func(campaign *Campaign) error //essa "função de campo" tem essa assinatura // e um contrato
}

func (s *ServiceImp) Create(newCampaign contract.NewCampaign) (string, error) {
	campaign, err := NewCampaign(newCampaign.Name, newCampaign.Content, newCampaign.Emails, newCampaign.CreatedBy)
	if err != nil {
		return "", err
	}

	err = s.Repository.Create(campaign)
	// erro de infra nunca deve ser
	// devolvido para o cliente
	// apenas uma mensagem com fizemos aqui
	if err != nil {
		return "", internalerrors.ErrInternal
	}

	return campaign.ID, nil
}

func (s *ServiceImp) GetByID(id string) (*contract.NewCampaignResponse, error) {
	campaign, err := s.Repository.GetByID(id)
	if err != nil {
		return nil, internalerrors.ProcessErrorToReturn(err)
	}

	if campaign == nil {
		return nil, nil
	}
	return &contract.NewCampaignResponse{
		ID:                   campaign.ID,
		Name:                 campaign.Name,
		Content:              campaign.Content,
		Status:               campaign.Status,
		AmountOfEmailsToSend: len(campaign.Contacts),
		CreatedBy:            campaign.CreatedBy,
	}, nil
}

func (s *ServiceImp) Get() (*[]contract.NewCampaignResponse, error) {
	var campaigns []contract.NewCampaignResponse
	campaignsRepository, err := s.Repository.Get()
	if err != nil {
		return nil, internalerrors.ErrInternal
	}

	for _, c := range campaignsRepository {
		campaigns = append(campaigns, contract.NewCampaignResponse{
			ID:      c.ID,
			Name:    c.Name,
			Content: c.Content,
			Status:  c.Status,
		})
	}

	return &campaigns, nil
}

func (s *ServiceImp) Delete(id string) error {
	campaign, err := s.Repository.GetByID(id)
	if err != nil {
		return internalerrors.ProcessErrorToReturn(err)
	}

	if campaign.Status != Pending {
		return errors.New("Campaign status invalid!")
	}

	campaign.Delete() // vem do campaign.go e um metodo
	err = s.Repository.Delete(campaign)
	if err != nil {
		return internalerrors.ErrInternal
	}
	return nil
}

func (s *ServiceImp) SendEmailAndUpdateStatus(campaignSaved *Campaign) {
	err := s.SendMail(campaignSaved) //passando a interface/contrato
	if err != nil {
		campaignSaved.Fail()
	} else {
		campaignSaved.Done()
	}
	s.Repository.Update(campaignSaved)
}

func (s *ServiceImp) Start(id string) error {
	campaignSaved, err := s.getAndValidateStatusPending(id)
	if err != nil {
		return err
	}

	// paralelizando tarefa (asyncrono)
	go s.SendEmailAndUpdateStatus(campaignSaved)

	campaignSaved.Started() //acontece primeiro
	err = s.Repository.Update(campaignSaved)
	if err != nil {
		return internalerrors.ErrInternal
	}
	return nil
}

func (s *ServiceImp) getAndValidateStatusPending(id string) (*Campaign, error) {
	campaign, err := s.Repository.GetByID(id)
	if err != nil {
		return nil, internalerrors.ProcessErrorToReturn(err)
	}

	if campaign.Status != Pending {
		return nil, errors.New("Campaign status invalid")
	}

	return campaign, nil
}
