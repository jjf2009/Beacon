package alertchannel

import "fmt"

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(projectID, channelType, webhookURL string) (AlertChannel, error) {
	if channelType != "discord" && channelType != "slack" {
		return AlertChannel{}, fmt.Errorf("invalid channel type %q (must be 'discord' or 'slack')", channelType)
	}
	return s.repo.Create(projectID, channelType, webhookURL)
}

func (s *Service) ListByProject(projectID string) ([]AlertChannel, error) {
	return s.repo.ListByProject(projectID)
}

func (s *Service) Delete(id string) (AlertChannel, error) {
	return s.repo.Delete(id)
}
