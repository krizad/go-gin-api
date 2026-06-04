package port

import (
	"context"

	"github.com/krizad/go-gin-api/internal/core/domain"
)

type ExampleService interface {
	CreateExample(ctx context.Context, name, email string) (*domain.Example, error)
	GetExample(ctx context.Context, id int64) (*domain.Example, error)
	GetExampleByEmail(ctx context.Context, email string) (*domain.Example, error)
	ListExamples(ctx context.Context) ([]domain.Example, error)
	UpdateExample(ctx context.Context, id int64, name, email string) (*domain.Example, error)
	PatchExample(ctx context.Context, id int64, name *string, email *string) (*domain.Example, error)
	DeleteExample(ctx context.Context, id int64) (bool, error)
}
