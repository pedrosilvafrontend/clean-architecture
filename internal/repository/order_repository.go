package repository

import "github.com/seuuser/clean-architecture-orders/internal/entity"

type OrderRepository interface {
	FindAll() ([]entity.Order, error)
	Create(order entity.Order) error
}
