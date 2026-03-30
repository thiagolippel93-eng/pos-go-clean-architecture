package repository

import (
	"clean-architecture/internal/entity"
	"database/sql"
)

type OrderRepository struct {
	DB *sql.DB
}

func NewOrderRepository(db *sql.DB) *OrderRepository {
	return &OrderRepository{DB: db}
}

func (r *OrderRepository) FindAll() ([]entity.Order, error) {
	rows, err := r.DB.Query("SELECT id, price, tax, final FROM orders")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []entity.Order
	for rows.Next() {
		var o entity.Order
		err := rows.Scan(&o.ID, &o.Price, &o.Tax, &o.Final)
		if err != nil {
			return nil, err
		}
		orders = append(orders, o)
	}
	return orders, nil
}

func (r *OrderRepository) Create(order *entity.Order) error {
	_, err := r.DB.Exec(
		"INSERT INTO orders (id, price, tax, final) VALUES ($1, $2, $3, $4)",
		order.ID, order.Price, order.Tax, order.Final,
	)
	return err
}
