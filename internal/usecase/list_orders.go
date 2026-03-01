package usecase

import (
	"github.com/seuuser/clean-architecture-orders/internal/entity"
	"github.com/seuuser/clean-architecture-orders/internal/repository"
)

type ListOrdersUseCase struct {
	OrderRepository repository.OrderRepository
}

func NewListOrdersUseCase(repo repository.OrderRepository) *ListOrdersUseCase {
	return &ListOrdersUseCase{OrderRepository: repo}
}

func (uc *ListOrdersUseCase) Execute() ([]entity.Order, error) {
	return uc.OrderRepository.FindAll()
}
