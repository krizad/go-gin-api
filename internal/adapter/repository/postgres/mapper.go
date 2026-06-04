package postgres

import (
	"github.com/krizad/go-gin-api/internal/adapter/repository/postgres/entity"
	"github.com/krizad/go-gin-api/internal/core/domain"
)

func toDomain(e entity.Example) domain.Example {
	return domain.Example{
		ID:        e.ID,
		Name:      e.Name,
		Email:     e.Email,
		CreatedAt: e.CreatedAt,
		UpdatedAt: e.UpdatedAt,
	}
}

func toDomainPtr(e *entity.Example) *domain.Example {
	if e == nil {
		return nil
	}
	d := toDomain(*e)
	return &d
}
