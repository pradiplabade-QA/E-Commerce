package database

import (
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/pradiplabade-QA/ecommerce/internal/models"
	"golang.org/x/crypto/bcrypt"
)

type Store struct {
	mu        sync.RWMutex
	Users     map[string]*models.User
	Products  map[string]*models.Product
	CartItems map[string]*models.CartItem
	Orders    map[string]*models.Order
	Reviews   map[string]*models.Review
}

var DB *Store

func Init() {
	DB = &Store{
		Users:     make(map[string]*models.User),
		Products:  make(map[string]*models.Product),
		CartItems: make(map[string]*models.CartItem),
		Orders:    make(map[string]*models.Order),
		Reviews:   make(map[string]*models.Review),
	}
	seedData()
}

func seedData() {
	hash, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	admin := &models.User{ID: uuid.New().String(), Name: "Admin User", Email: "admin@store.com",
		PasswordHash: string(hash), Role: "admin", CreatedAt: time.Now()}
	DB.Users[admin.ID] = admin

	hash2, _ := bcrypt.GenerateFromPassword([]byte("user123"), bcrypt.DefaultCost)
	customer := &models.User{ID: uuid.New().String(), Name: "John Doe", Email: "john@example.com",
		PasswordHash: string(hash2), Role: "customer", CreatedAt: time.Now()}
	DB.Users[customer.ID] = customer

	products := []models.Product{
		{ID: uuid.New().String(), Name: "Wireless Noise-Cancelling Headphones", Description: "Premium over-ear headphones with 30hr battery and active noise cancellation.", Price: 299.99, Stock: 45, Category: "Electronics", ImageURL: "https://images.unsplash.com/photo-1505740420928-5e560c06d30e?w=400", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: uuid.New().String(), Name: "Mechanical Keyboard", Description: "Tactile clicky switches, RGB backlit, TKL layout.", Price: 149.99, Stock: 30, Category: "Electronics", ImageURL: "https://images.unsplash.com/photo-1511467687858-23d96c32e4ae?w=400", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: uuid.New().String(), Name: "Running Shoes - Pro Series", Description: "Lightweight foam sole, breathable mesh upper.", Price: 129.99, Stock: 60, Category: "Sports", ImageURL: "https://images.unsplash.com/photo-1542291026-7eec264c27ff?w=400", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: uuid.New().String(), Name: "Stainless Steel Water Bottle", Description: "Double-wall vacuum insulated. Keeps cold 24hr, hot 12hr.", Price: 34.99, Stock: 120, Category: "Sports", ImageURL: "https://images.unsplash.com/photo-1602143407151-7111542de6e8?w=400", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: uuid.New().String(), Name: "Minimalist Leather Watch", Description: "Japanese quartz movement, genuine leather strap, 5ATM water resistant.", Price: 199.99, Stock: 25, Category: "Fashion", ImageURL: "https://images.unsplash.com/photo-1523275335684-37898b6baf30?w=400", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: uuid.New().String(), Name: "Coffee Maker - Drip Pro", Description: "12-cup programmable coffee maker with built-in grinder.", Price: 89.99, Stock: 40, Category: "Home", ImageURL: "https://images.unsplash.com/photo-1517668808822-9ebb02f2a0e6?w=400", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: uuid.New().String(), Name: "4K Webcam", Description: "Ultra HD 4K resolution, built-in mic, auto-focus.", Price: 119.99, Stock: 55, Category: "Electronics", ImageURL: "https://images.unsplash.com/photo-1596558450268-9c27524ba856?w=400", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: uuid.New().String(), Name: "Yoga Mat Premium", Description: "6mm thick eco-friendly TPE mat, non-slip surface.", Price: 49.99, Stock: 80, Category: "Sports", ImageURL: "https://images.unsplash.com/photo-1601925228148-218efba6b2ec?w=400", CreatedAt: time.Now(), UpdatedAt: time.Now()},
	}
	for i := range products {
		DB.Products[products[i].ID] = &products[i]
	}
}

func (s *Store) CreateUser(u *models.User) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Users[u.ID] = u
}

func (s *Store) FindUserByEmail(email string) *models.User {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, u := range s.Users {
		if u.Email == email {
			return u
		}
	}
	return nil
}

func (s *Store) FindUserByID(id string) *models.User {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.Users[id]
}

func (s *Store) GetAllProducts(category, search string, page, perPage int) ([]*models.Product, int) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var filtered []*models.Product
	for _, p := range s.Products {
		if category != "" && p.Category != category {
			continue
		}
		if search != "" && !strings.Contains(strings.ToLower(p.Name), search) && !strings.Contains(strings.ToLower(p.Description), search) {
			continue
		}
		filtered = append(filtered, p)
	}
	total := len(filtered)
	start := (page - 1) * perPage
	if start >= total {
		return []*models.Product{}, total
	}
	end := start + perPage
	if end > total {
		end = total
	}
	return filtered[start:end], total
}

func (s *Store) GetProductByID(id string) *models.Product {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.Products[id]
}

func (s *Store) CreateProduct(p *models.Product) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Products[p.ID] = p
}

func (s *Store) UpdateProduct(p *models.Product) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Products[p.ID] = p
}

func (s *Store) DeleteProduct(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.Products, id)
}

func (s *Store) GetCartItems(userID string) []*models.CartItem {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var items []*models.CartItem
	for _, item := range s.CartItems {
		if item.UserID == userID {
			if p, ok := s.Products[item.ProductID]; ok {
				item.Product = p
			}
			items = append(items, item)
		}
	}
	return items
}

func (s *Store) AddToCart(item *models.CartItem) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := item.UserID + ":" + item.ProductID
	if existing, ok := s.CartItems[key]; ok {
		existing.Quantity += item.Quantity
	} else {
		s.CartItems[key] = item
	}
}

func (s *Store) UpdateCartItem(userID, productID string, quantity int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := userID + ":" + productID
	if item, ok := s.CartItems[key]; ok {
		item.Quantity = quantity
		return true
	}
	return false
}

func (s *Store) RemoveFromCart(userID, productID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.CartItems, userID+":"+productID)
}

func (s *Store) ClearCart(userID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for key, item := range s.CartItems {
		if item.UserID == userID {
			delete(s.CartItems, key)
		}
	}
}

func (s *Store) CreateOrder(o *models.Order) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Orders[o.ID] = o
}

func (s *Store) GetOrdersByUser(userID string) []*models.Order {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var orders []*models.Order
	for _, o := range s.Orders {
		if o.UserID == userID {
			orders = append(orders, o)
		}
	}
	return orders
}

func (s *Store) GetOrderByID(id string) *models.Order {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.Orders[id]
}

func (s *Store) GetAllOrders() []*models.Order {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var orders []*models.Order
	for _, o := range s.Orders {
		orders = append(orders, o)
	}
	return orders
}

func (s *Store) UpdateOrderStatus(id, status string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if o, ok := s.Orders[id]; ok {
		o.Status = status
		o.UpdatedAt = time.Now()
		return true
	}
	return false
}

func (s *Store) AddReview(r *models.Review) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Reviews[r.ID] = r
}

func (s *Store) GetReviewsByProduct(productID string) []*models.Review {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var reviews []*models.Review
	for _, r := range s.Reviews {
		if r.ProductID == productID {
			if u, ok := s.Users[r.UserID]; ok {
				r.UserName = u.Name
			}
			reviews = append(reviews, r)
		}
	}
	return reviews
}
