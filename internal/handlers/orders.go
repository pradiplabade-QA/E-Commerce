package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/pradiplabade-QA/ecommerce/internal/database"
	"github.com/pradiplabade-QA/ecommerce/internal/middleware"
	"github.com/pradiplabade-QA/ecommerce/internal/models"
)

func PlaceOrder(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetClaims(r)
	var req models.PlaceOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Address == "" {
		respondError(w, http.StatusBadRequest, "delivery address is required")
		return
	}

	cartItems := database.DB.GetCartItems(claims.UserID)
	if len(cartItems) == 0 {
		respondError(w, http.StatusBadRequest, "cart is empty")
		return
	}

	var orderItems []models.OrderItem
	var total float64
	for _, ci := range cartItems {
		product := database.DB.GetProductByID(ci.ProductID)
		if product == nil {
			continue
		}
		if product.Stock < ci.Quantity {
			respondError(w, http.StatusBadRequest, "insufficient stock for: "+product.Name)
			return
		}
		product.Stock -= ci.Quantity
		database.DB.UpdateProduct(product)

		orderItems = append(orderItems, models.OrderItem{ID: uuid.New().String(), ProductID: ci.ProductID, Product: product, Quantity: ci.Quantity, Price: product.Price})
		total += product.Price * float64(ci.Quantity)
	}

	order := &models.Order{ID: uuid.New().String(), UserID: claims.UserID, Items: orderItems, TotalAmount: total, Status: "pending", Address: req.Address, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	database.DB.CreateOrder(order)
	database.DB.ClearCart(claims.UserID)

	respondJSON(w, http.StatusCreated, models.APIResponse{Success: true, Data: order})
}

func GetMyOrders(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetClaims(r)
	orders := database.DB.GetOrdersByUser(claims.UserID)
	if orders == nil {
		orders = []*models.Order{}
	}
	respondJSON(w, http.StatusOK, models.APIResponse{Success: true, Data: orders})
}

func GetOrder(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetClaims(r)
	id := mux.Vars(r)["id"]
	order := database.DB.GetOrderByID(id)
	if order == nil {
		respondError(w, http.StatusNotFound, "order not found")
		return
	}
	if order.UserID != claims.UserID && claims.Role != "admin" {
		respondError(w, http.StatusForbidden, "access denied")
		return
	}
	respondJSON(w, http.StatusOK, models.APIResponse{Success: true, Data: order})
}

func GetAllOrders(w http.ResponseWriter, r *http.Request) {
	orders := database.DB.GetAllOrders()
	if orders == nil {
		orders = []*models.Order{}
	}
	respondJSON(w, http.StatusOK, models.APIResponse{Success: true, Data: orders})
}

func UpdateOrderStatus(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var req models.UpdateOrderStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	validStatuses := map[string]bool{"pending": true, "processing": true, "shipped": true, "delivered": true, "cancelled": true}
	if !validStatuses[req.Status] {
		respondError(w, http.StatusBadRequest, "invalid status")
		return
	}
	if !database.DB.UpdateOrderStatus(id, req.Status) {
		respondError(w, http.StatusNotFound, "order not found")
		return
	}
	respondJSON(w, http.StatusOK, models.APIResponse{Success: true, Message: "order status updated"})
}
