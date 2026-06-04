package service

import (
	"context"

	"github.com/krizad/go-gin-api/internal/core/domain"
	"github.com/krizad/go-gin-api/internal/core/port"
)

type exampleService struct {
	repo port.ExampleRepository
}

func NewExampleService(repo port.ExampleRepository) port.ExampleService {
	return &exampleService{repo: repo}
}

func (s *exampleService) CreateExample(ctx context.Context, name, email string) (*domain.Example, error) {
	return s.repo.Create(ctx, name, email)
}

func (s *exampleService) GetExample(ctx context.Context, id int64) (*domain.Example, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *exampleService) GetExampleByEmail(ctx context.Context, email string) (*domain.Example, error) {
	return s.repo.GetByEmail(ctx, email)
}

func (s *exampleService) ListExamples(ctx context.Context) ([]domain.Example, error) {
	return s.repo.List(ctx)
}

func (s *exampleService) UpdateExample(ctx context.Context, id int64, name, email string) (*domain.Example, error) {
	return s.repo.Update(ctx, id, name, email)
}

func (s *exampleService) PatchExample(ctx context.Context, id int64, name *string, email *string) (*domain.Example, error) {
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, nil // not found
	}

	if name != nil {
		existing.Name = *name
	}
	if email != nil {
		existing.Email = *email
	}

	return s.repo.Update(ctx, id, existing.Name, existing.Email)
}

func (s *exampleService) DeleteExample(ctx context.Context, id int64) (bool, error) {
	return s.repo.Delete(ctx, id)
}
