package usecase

import "clean-architecture/internal/entity"

type OrderRepository interface {
	FindAll() ([]entity.Order, error)
}

type ListOrdersUseCase struct {
	Repo OrderRepository
}

func NewListOrdersUseCase(repo OrderRepository) *ListOrdersUseCase {
	return &ListOrdersUseCase{Repo: repo}
}

func (uc *ListOrdersUseCase) Execute() ([]entity.Order, error) {
	return uc.Repo.FindAll()
}
