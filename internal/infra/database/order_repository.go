package database

import (
	"database/sql"

	"github.com/pedrosilvafrontend/clean-architecture/internal/entity"
)

type OrderRepository struct {
	DB *sql.DB
}

func NewOrderRepository(db *sql.DB) *OrderRepository {
	return &OrderRepository{DB: db}
}

func (r *OrderRepository) FindAll() ([]entity.Order, error) {
	rows, err := r.DB.Query("SELECT id, price, tax FROM orders")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []entity.Order
	for rows.Next() {
		var o entity.Order
		if err := rows.Scan(&o.ID, &o.Price, &o.Tax); err != nil {
			return nil, err
		}
		orders = append(orders, o)
	}
	return orders, nil
}

func (r *OrderRepository) Create(order entity.Order) error {
	_, err := r.DB.Exec(
		"INSERT INTO orders (id, price, tax) VALUES ($1, $2, $3)",
		order.ID, order.Price, order.Tax,
	)
	return err
}
