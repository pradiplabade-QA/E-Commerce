package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/yourusername/ecommerce/internal/database"
	"github.com/yourusername/ecommerce/internal/middleware"
	"github.com/yourusername/ecommerce/internal/models"
)

func GetCart(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetClaims(r)
	items := database.DB.GetCartItems(claims.UserID)
	if items == nil {
		items = []*models.CartItem{}
	}

	var total float64
	for _, item := range items {
		if item.Product != nil {
			total += item.Product.Price * float64(item.Quantity)
		}
	}

	respondJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Data: map[string]interface{}{
			"items": items,
			"total": total,
		},
	})
}

func AddToCart(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetClaims(r)
	var req models.AddToCartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.ProductID == "" || req.Quantity < 1 {
		respondError(w, http.StatusBadRequest, "product_id and quantity >= 1 are required")
		return
	}
	product := database.DB.GetProductByID(req.ProductID)
	if product == nil {
		respondError(w, http.StatusNotFound, "product not found")
		return
	}
	if product.Stock < req.Quantity {
		respondError(w, http.StatusBadRequest, "insufficient stock")
		return
	}
	item := &models.CartItem{
		ID:        uuid.New().String(),
		UserID:    claims.UserID,
		ProductID: req.ProductID,
		Quantity:  req.Quantity,
		CreatedAt: time.Now(),
	}
	database.DB.AddToCart(item)
	respondJSON(w, http.StatusOK, models.APIResponse{Success: true, Message: "added to cart"})
}

func UpdateCartItem(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetClaims(r)
	productID := mux.Vars(r)["product_id"]
	var req struct {
		Quantity int `json:"quantity"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Quantity < 1 {
		respondError(w, http.StatusBadRequest, "quantity >= 1 required")
		return
	}
	if !database.DB.UpdateCartItem(claims.UserID, productID, req.Quantity) {
		respondError(w, http.StatusNotFound, "cart item not found")
		return
	}
	respondJSON(w, http.StatusOK, models.APIResponse{Success: true, Message: "cart updated"})
}

func RemoveFromCart(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetClaims(r)
	productID := mux.Vars(r)["product_id"]
	database.DB.RemoveFromCart(claims.UserID, productID)
	respondJSON(w, http.StatusOK, models.APIResponse{Success: true, Message: "item removed"})
}
