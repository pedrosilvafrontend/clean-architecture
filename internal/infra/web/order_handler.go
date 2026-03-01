package web

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/pedrosilvafrontend/clean-architecture/internal/entity"
	"github.com/pedrosilvafrontend/clean-architecture/internal/usecase"
)

type OrderHandler struct {
	ListOrdersUseCase *usecase.ListOrdersUseCase
	OrderRepo         interface {
		Create(order entity.Order) error
	}
}

func (h *OrderHandler) Routes() http.Handler {
	r := chi.NewRouter()

	r.Get("/order", h.ListOrders)
	r.Post("/order", h.CreateOrder)

	return r
}

func (h *OrderHandler) ListOrders(w http.ResponseWriter, r *http.Request) {
	orders, err := h.ListOrdersUseCase.Execute()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	json.NewEncoder(w).Encode(orders)
}

func (h *OrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	var order entity.Order
	json.NewDecoder(r.Body).Decode(&order)

	if err := h.OrderRepo.Create(order); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	w.WriteHeader(http.StatusCreated)
}
