package httpmodel

import "time"

type RegisterRequest struct {
	Name     string `json:"name" example:"azmi"`
	Email    string `json:"email" example:"azmi@example.com"`
	Password string `json:"password" example:"password123"`
}

type UserResponse struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type RegisterResponse struct {
	Message string       `json:"message" example:"success"`
	Data    UserResponse `json:"user"`
}

type LoginRequest struct {
	Email    string `json:"email" example:"azmi@example.com"`
	Password string `json:"password" example:"password123"`
}

type LoginResponse struct {
	Message string `json:"message" example:"success"`
	Token   string `json:"token"`
}

type CartItem struct {
	CartID   int    `json:"cart_id" example:"1"`
	MenuID   int    `json:"menu_id" example:"1"`
	Name     string `json:"name" example:"Kopi Susu"`
	Price    int    `json:"price" example:"10000"`
	Quantity int    `json:"quantity" example:"2"`
	SubTotal int    `json:"subtotal" example:"20000"`
}

type GetCartResponse struct {
	Items      []CartItem `json:"items"`
	TotalPrice int        `json:"total_price" example:"20000"`
}

type CreateCartRequest struct {
	MenuID   int `json:"menu_id" example:"1"`
	Quantity int `json:"quantity" example:"2"`
}

type CreateCartResponse struct {
	Message string `json:"message" example:"success add menu to cart"`
}

type DeleteCartResponse struct {
	Message string `json:"message" example:"success remove item to cart"`
}

type CreateOrderResponse struct {
	Message    string `json:"message" example:"order created successfully"`
	OrderID    int    `json:"order_id" example:"1"`
	TotalPrice int    `json:"total_price" example:"20000"`
}

type OrderResponse struct {
	ID     int                 	   `json:"id"`
	TotalPrice int                 `json:"total_price"`
	CreatedAt  time.Time           `json:"created_at"`
	Items      []OrderItemResponse `json:"items"`
}

type OrderItemResponse struct {
	MenuID   int `json:"menu_id"`
	Name  string `json:"name"`
	Price    int `json:"price"`
	Quantity int `json:"quantity"`
}

type ErrorResponse struct {
	Message string `json:"message"`
}