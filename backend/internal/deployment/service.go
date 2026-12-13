package deployment

import "time"

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(projectID, version, commit, environment, deployedBy string) (Deployment, error) {
	return s.repo.Create(projectID, version, commit, environment, deployedBy)
}

func (s *Service) ListByProject(projectID string) ([]Deployment, error) {
	return s.repo.ListByProject(projectID)
}

func (s *Service) GetLatestBefore(projectID string, before time.Time) (*Deployment, error) {
	return s.repo.GetLatestBefore(projectID, before)
}
