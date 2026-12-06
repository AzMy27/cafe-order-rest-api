package entity

import "time"

type User struct {
	ID       int    `json:"id" gorm:"primaryKey;column:id"`
	Name     string `json:"name" gorm:"column:name"`
	Email    string `json:"email" gorm:"column:email"`
	Password string `json:"-" gorm:"column:password"`
}

type Menu struct {
	ID       int    `json:"id" gorm:"primaryKey;column:id"`
	Name     string `json:"name" gorm:"column:name"`
	Category string `json:"category" gorm:"column:category"`
	Price    int    `json:"price" gorm:"column:price"`
	Stock    int    `json:"stock" gorm:"column:stock"`
}

type Cart struct {
	ID        int       `json:"id" gorm:"primaryKey;column:id"`
	UserID    int       `json:"user_id" gorm:"column:user_id"`
	MenuID    int       `json:"menu_id" gorm:"column:menu_id"`
	Quantity  int       `json:"quantity" gorm:"column:quantity"`
	CreatedAt time.Time `json:"created_at" gorm:"column:created_at"`
	Menu      Menu      `json:"menu" gorm:"foreignKey:MenuID"`
}

type Order struct {
	ID         int         `json:"id" gorm:"primaryKey;column:id"`
	UserID     int         `json:"user_id" gorm:"column:user_id"`
	TotalPrice int         `json:"total_price" gorm:"column:total_price"`
	CreatedAt  time.Time   `json:"created_at" gorm:"column:created_at"`
	Items      []OrderItem `json:"items" gorm:"foreignKey:OrderID"`
}

type OrderItem struct {
	ID       int `json:"id" gorm:"primaryKey;column:id"`
	OrderID  int `json:"order_id" gorm:"column:order_id"`
	MenuID   int `json:"menu_id" gorm:"column:menu_id"`
	Quantity int `json:"quantity" gorm:"column:quantity"`
	Price    int `json:"price" gorm:"column:price"`
	Menu	 Menu `json:"menu" gorm:"foreignKey:MenuID"`
}