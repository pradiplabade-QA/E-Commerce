package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/gorilla/mux"
	"github.com/pradiplabade-QA/ecommerce/internal/database"
	"github.com/pradiplabade-QA/ecommerce/internal/handlers"
	"github.com/pradiplabade-QA/ecommerce/internal/middleware"
	"github.com/rs/cors"
)

func main() {
	database.Init()

	r := mux.NewRouter()
	r.Use(loggingMiddleware)

	api := r.PathPrefix("/api/v1").Subrouter()

	api.HandleFunc("/auth/register", handlers.Register).Methods("POST")
	api.HandleFunc("/auth/login", handlers.Login).Methods("POST")

	api.HandleFunc("/products", handlers.GetProducts).Methods("GET")
	api.HandleFunc("/products/categories", handlers.GetCategories).Methods("GET")
	api.HandleFunc("/products/{id}", handlers.GetProduct).Methods("GET")
	api.HandleFunc("/products/{id}/reviews", handlers.GetProductReviews).Methods("GET")

	auth := api.NewRoute().Subrouter()
	auth.Use(middleware.AuthMiddleware)

	auth.HandleFunc("/auth/me", handlers.Me).Methods("GET")
	auth.HandleFunc("/cart", handlers.GetCart).Methods("GET")
	auth.HandleFunc("/cart", handlers.AddToCart).Methods("POST")
	auth.HandleFunc("/cart/{product_id}", handlers.UpdateCartItem).Methods("PUT")
	auth.HandleFunc("/cart/{product_id}", handlers.RemoveFromCart).Methods("DELETE")
	auth.HandleFunc("/orders", handlers.PlaceOrder).Methods("POST")
	auth.HandleFunc("/orders", handlers.GetMyOrders).Methods("GET")
	auth.HandleFunc("/orders/{id}", handlers.GetOrder).Methods("GET")
	auth.HandleFunc("/products/{id}/reviews", handlers.AddReview).Methods("POST")

	admin := api.NewRoute().Subrouter()
	admin.Use(middleware.AuthMiddleware)
	admin.Use(middleware.AdminMiddleware)

	admin.HandleFunc("/admin/products", handlers.CreateProduct).Methods("POST")
	admin.HandleFunc("/admin/products/{id}", handlers.UpdateProduct).Methods("PUT")
	admin.HandleFunc("/admin/products/{id}", handlers.DeleteProduct).Methods("DELETE")
	admin.HandleFunc("/admin/orders", handlers.GetAllOrders).Methods("GET")
	admin.HandleFunc("/admin/orders/{id}", handlers.UpdateOrderStatus).Methods("PUT")

	frontendDir, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}
	frontendDir = filepath.Join(frontendDir, "frontend")
	if _, statErr := os.Stat(frontendDir); statErr != nil {
		_, currentFile, _, _ := runtime.Caller(0)
		frontendDir = filepath.Join(filepath.Dir(currentFile), "..", "..", "frontend")
	}
	fs := http.FileServer(http.Dir(frontendDir))
	r.PathPrefix("/").Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			http.NotFound(w, r)
			return
		}
		if r.URL.Path == "/" || r.URL.Path == "/index.html" {
			http.ServeFile(w, r, filepath.Join(frontendDir, "index.html"))
			return
		}
		if strings.Contains(r.URL.Path, ".") {
			fs.ServeHTTP(w, r)
			return
		}
		http.ServeFile(w, r, filepath.Join(frontendDir, "index.html"))
	}))

	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Authorization", "Content-Type"},
		AllowCredentials: false,
	})

	port := "8000"
	fmt.Printf("\n🚀 E-Commerce API running at http://localhost:%s\n", port)
	fmt.Println("📦 Frontend:  http://localhost:" + port)
	fmt.Println("📚 API Base:  http://localhost:" + port + "/api/v1")
	fmt.Println("Seed credentials:")
	fmt.Println("  Admin:    admin@store.com / admin123")
	fmt.Println("  Customer: john@example.com / user123")

	log.Fatal(http.ListenAndServe(":"+port, c.Handler(r)))
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s %s", r.RemoteAddr, r.Method, r.URL)
		next.ServeHTTP(w, r)
	})
}
