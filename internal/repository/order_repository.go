package repository

import "github.com/pedrosilvafrontend/clean-architecture/internal/entity"

type OrderRepository interface {
	FindAll() ([]entity.Order, error)
	Create(order entity.Order) error
}
