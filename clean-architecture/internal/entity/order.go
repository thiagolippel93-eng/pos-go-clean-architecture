package entity

type Order struct {
	ID    string
	Price float64
	Tax   float64
	Final float64
}

type OrderRepository interface {
	FindAll() ([]Order, error)
	Create(order *Order) error
}
