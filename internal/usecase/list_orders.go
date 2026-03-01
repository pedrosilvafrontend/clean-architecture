package usecase

import (
	"github.com/pedrosilvafrontend/clean-architecture/internal/entity"
	"github.com/pedrosilvafrontend/clean-architecture/internal/repository"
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
