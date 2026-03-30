package web

import (
	"clean-architecture/internal/entity"
	"clean-architecture/internal/usecase"
	"encoding/json"
	"net/http"
)

type WebHandler struct {
	ListOrders *usecase.ListOrdersUseCase
	Repository entity.OrderRepository
}

func (h *WebHandler) ListOrdersHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		h.CreateOrderHandler(w, r)
		return
	}

	orders, err := h.ListOrders.Execute()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(orders)
}

func (h *WebHandler) CreateOrderHandler(w http.ResponseWriter, r *http.Request) {
	var order entity.Order
	if err := json.NewDecoder(r.Body).Decode(&order); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := h.Repository.Create(&order); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(order)
}
