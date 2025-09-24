package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// User Data Structures
type User struct {
	UserID   string `json:"userId"`
	Username string `json:"username"`
	Password string `json:"-"` // Omit password from JSON responses
}

type Product struct {
	ProductID string `json:"productId"`
	Name      string `json:"name"`
	Price     int    `json:"price"`
}

type CartItem struct {
	Product
	Quantity int `json:"quantity"`
}

type Cart struct {
	CartID string     `json:"cartId"`
	Items  []CartItem `json:"items"`
	Total  int        `json:"total"`
}

// In-Memory Database
var users = []User{
	{UserID: "user123", Username: "qa.user", Password: "password123"},
}

var products = []Product{
	{ProductID: "prod001", Name: "Wireless Mouse", Price: 250000},
	{ProductID: "prod002", Name: "Mechanical Keyboard", Price: 750000},
}

// Global variable for cart state (for simplicity in this demo)
var cart = Cart{CartID: "cart-abc-123", Items: []CartItem{}, Total: 0}

// Helper Function for sending JSON responses ---
func sendJSONResponse(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

// Handler Main for Vercel ---
func Handler(w http.ResponseWriter, r *http.Request) {
	// Simple routing based on URL path and HTTP method
	switch r.URL.Path {
	case "/auth/login":
		handleLogin(w, r)
	case "/products":
		handleGetProducts(w, r)
	case "/cart":
		if r.Method == http.MethodPost {
			handleAddToCart(w, r)
		} else if r.Method == http.MethodGet {
			handleGetCart(w, r)
		} else {
			http.NotFound(w, r)
		}
	case "/checkout":
		handleCheckout(w, r)
	default:
		sendJSONResponse(w, http.StatusOK, map[string]string{"message": "E-commerce Go API is running!"})
	}
}

// Endpoint Logic
func handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid method", http.StatusMethodNotAllowed)
		return
	}

	var reqUser struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&reqUser); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	for _, user := range users {
		if user.Username == reqUser.Username && user.Password == reqUser.Password {
			sendJSONResponse(w, http.StatusOK, map[string]string{
				"token":  "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.fakedemo.go.token",
				"userId": user.UserID,
			})
			return
		}
	}
	sendJSONResponse(w, http.StatusUnauthorized, map[string]string{"message": "Invalid credentials"})
}

func handleGetProducts(w http.ResponseWriter, r *http.Request) {
	sendJSONResponse(w, http.StatusOK, products)
}

func handleGetCart(w http.ResponseWriter, r *http.Request) {
	sendJSONResponse(w, http.StatusOK, cart)
}

func handleAddToCart(w http.ResponseWriter, r *http.Request) {
	var itemReq struct {
		ProductID string `json:"productId"`
		Quantity  int    `json:"quantity"`
	}
	if err := json.NewDecoder(r.Body).Decode(&itemReq); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	for _, p := range products {
		if p.ProductID == itemReq.ProductID {
			cart.Items = append(cart.Items, CartItem{Product: p, Quantity: itemReq.Quantity})
			cart.Total += p.Price * itemReq.Quantity
			sendJSONResponse(w, http.StatusOK, map[string]string{
				"message": "Product added to cart successfully",
				"cartId":  cart.CartID,
			})
			return
		}
	}
	sendJSONResponse(w, http.StatusNotFound, map[string]string{"message": "Product not found"})
}

func handleCheckout(w http.ResponseWriter, r *http.Request) {
	if len(cart.Items) == 0 {
		sendJSONResponse(w, http.StatusBadRequest, map[string]string{"message": "Cart is empty"})
		return
	}

	order := map[string]interface{}{
		"orderId":     fmt.Sprintf("ord-xyz-go-%d", time.Now().Unix()%1000),
		"status":      "Pending Payment",
		"totalAmount": cart.Total,
		"message":     "Order created successfully",
	}

	// Reset cart after checkout
	cart = Cart{CartID: "cart-abc-123", Items: []CartItem{}, Total: 0}

	sendJSONResponse(w, http.StatusCreated, order)
}
