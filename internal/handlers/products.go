package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/pradiplabade-QA/ecommerce/internal/database"
	"github.com/pradiplabade-QA/ecommerce/internal/models"
)

func GetProducts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	category := q.Get("category")
	search := strings.ToLower(q.Get("search"))
	page, _ := strconv.Atoi(q.Get("page"))
	perPage, _ := strconv.Atoi(q.Get("per_page"))
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 50 {
		perPage = 10
	}

	all, total := database.DB.GetAllProducts(category, search, page, perPage)
	respondJSON(w, http.StatusOK, models.APIResponse{Success: true, Data: models.PaginatedResponse{Items: all, Total: total, Page: page, PerPage: perPage}})
}

func GetProduct(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	product := database.DB.GetProductByID(id)
	if product == nil {
		respondError(w, http.StatusNotFound, "product not found")
		return
	}
	respondJSON(w, http.StatusOK, models.APIResponse{Success: true, Data: product})
}

func CreateProduct(w http.ResponseWriter, r *http.Request) {
	var req models.ProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Name == "" || req.Price <= 0 {
		respondError(w, http.StatusBadRequest, "name and valid price are required")
		return
	}
	product := &models.Product{ID: uuid.New().String(), Name: req.Name, Description: req.Description, Price: req.Price, Stock: req.Stock, Category: req.Category, ImageURL: req.ImageURL, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	database.DB.CreateProduct(product)
	respondJSON(w, http.StatusCreated, models.APIResponse{Success: true, Data: product})
}

func UpdateProduct(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	product := database.DB.GetProductByID(id)
	if product == nil {
		respondError(w, http.StatusNotFound, "product not found")
		return
	}
	var req models.ProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Name != "" {
		product.Name = req.Name
	}
	if req.Description != "" {
		product.Description = req.Description
	}
	if req.Price > 0 {
		product.Price = req.Price
	}
	if req.Stock >= 0 {
		product.Stock = req.Stock
	}
	if req.Category != "" {
		product.Category = req.Category
	}
	if req.ImageURL != "" {
		product.ImageURL = req.ImageURL
	}
	product.UpdatedAt = time.Now()
	database.DB.UpdateProduct(product)
	respondJSON(w, http.StatusOK, models.APIResponse{Success: true, Data: product})
}

func DeleteProduct(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	if database.DB.GetProductByID(id) == nil {
		respondError(w, http.StatusNotFound, "product not found")
		return
	}
	database.DB.DeleteProduct(id)
	respondJSON(w, http.StatusOK, models.APIResponse{Success: true, Message: "product deleted"})
}

func GetCategories(w http.ResponseWriter, r *http.Request) {
	all, _ := database.DB.GetAllProducts("", "", 1, 1000)
	seen := map[string]bool{}
	var cats []string
	for _, p := range all {
		if !seen[p.Category] && p.Category != "" {
			seen[p.Category] = true
			cats = append(cats, p.Category)
		}
	}
	respondJSON(w, http.StatusOK, models.APIResponse{Success: true, Data: cats})
}

func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, status int, msg string) {
	respondJSON(w, status, models.APIResponse{Success: false, Message: msg})
}
