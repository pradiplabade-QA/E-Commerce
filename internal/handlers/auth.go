package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/pradiplabade-QA/ecommerce/internal/database"
	"github.com/pradiplabade-QA/ecommerce/internal/middleware"
	"github.com/pradiplabade-QA/ecommerce/internal/models"
	"golang.org/x/crypto/bcrypt"
)

func Register(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Name == "" || req.Email == "" || req.Password == "" {
		respondError(w, http.StatusBadRequest, "name, email and password are required")
		return
	}
	if database.DB.FindUserByEmail(req.Email) != nil {
		respondError(w, http.StatusConflict, "email already registered")
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "could not hash password")
		return
	}
	user := &models.User{
		ID:           uuid.New().String(),
		Name:         req.Name,
		Email:        req.Email,
		PasswordHash: string(hash),
		Role:         "customer",
		CreatedAt:    time.Now(),
	}
	database.DB.CreateUser(user)

	token, err := middleware.GenerateToken(user)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "could not generate token")
		return
	}
	respondJSON(w, http.StatusCreated, models.APIResponse{Success: true, Data: models.AuthResponse{Token: token, User: user}})
}

func Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	user := database.DB.FindUserByEmail(req.Email)
	if user == nil {
		respondError(w, http.StatusUnauthorized, "invalid email or password")
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		respondError(w, http.StatusUnauthorized, "invalid email or password")
		return
	}
	token, err := middleware.GenerateToken(user)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "could not generate token")
		return
	}
	respondJSON(w, http.StatusOK, models.APIResponse{Success: true, Data: models.AuthResponse{Token: token, User: user}})
}

func Me(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetClaims(r)
	user := database.DB.FindUserByID(claims.UserID)
	if user == nil {
		respondError(w, http.StatusNotFound, "user not found")
		return
	}
	respondJSON(w, http.StatusOK, models.APIResponse{Success: true, Data: user})
}
