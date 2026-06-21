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

func AddReview(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetClaims(r)
	productID := mux.Vars(r)["id"]

	if database.DB.GetProductByID(productID) == nil {
		respondError(w, http.StatusNotFound, "product not found")
		return
	}

	var req models.ReviewRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Rating < 1 || req.Rating > 5 {
		respondError(w, http.StatusBadRequest, "rating must be between 1 and 5")
		return
	}

	review := &models.Review{ID: uuid.New().String(), ProductID: productID, UserID: claims.UserID, Rating: req.Rating, Comment: req.Comment, CreatedAt: time.Now()}
	database.DB.AddReview(review)
	respondJSON(w, http.StatusCreated, models.APIResponse{Success: true, Data: review})
}

func GetProductReviews(w http.ResponseWriter, r *http.Request) {
	productID := mux.Vars(r)["id"]
	if database.DB.GetProductByID(productID) == nil {
		respondError(w, http.StatusNotFound, "product not found")
		return
	}
	reviews := database.DB.GetReviewsByProduct(productID)
	if reviews == nil {
		reviews = []*models.Review{}
	}
	respondJSON(w, http.StatusOK, models.APIResponse{Success: true, Data: reviews})
}
