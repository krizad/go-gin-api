package port

import (
	"context"

	"github.com/krizad/go-gin-api/internal/core/domain"
)

type ExampleRepository interface {
	Create(ctx context.Context, name, email string) (*domain.Example, error)
	GetByID(ctx context.Context, id int64) (*domain.Example, error)
	GetByEmail(ctx context.Context, email string) (*domain.Example, error)
	List(ctx context.Context) ([]domain.Example, error)
	Update(ctx context.Context, id int64, name, email string) (*domain.Example, error)
	Delete(ctx context.Context, id int64) (bool, error)
	Count(ctx context.Context) (int, error)
}

type HealthChecker interface {
	Ping(ctx context.Context) error
}
