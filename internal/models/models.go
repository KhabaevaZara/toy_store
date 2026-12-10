package models

import (
	"gorm.io/gorm"
	"time"
)

// User — администраторы или клиенты
type User struct {
	gorm.Model
	Name     string `json:"name"`
	Email    string `gorm:"uniqueIndex" json:"email"`
	Password string `json:"-"`
	Role     string `gorm:"default:'customer'" json:"role"` // 'admin' или 'customer'
}

// Category — категории игрушек
type Category struct {
	gorm.Model
	Name string `gorm:"uniqueIndex" json:"name"`
	Slug string `gorm:"uniqueIndex" json:"slug"`
}

// Toy — расширенная модель игрушки
type Toy struct {
	gorm.Model
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Price       float64  `json:"price"`
	Stock       int      `json:"stock"`
	AgeGroup    string   `json:"age_group"`
	ImageURL    string   `json:"image_url"`
	CategoryID  uint     `json:"category_id"`
	Category    Category `json:"category"`
	Reviews     []Review `json:"reviews,omitempty"`
}

// Review — отзывы на игрушки
type Review struct {
	gorm.Model
	ToyID     uint   `json:"toy_id"`
	UserName  string `json:"user_name"`
	Rating    int    `gorm:"check:rating >= 1 AND rating <= 5" json:"rating"`
	Comment   string `json:"comment"`
	CreatedAt time.Time
}

// Order — заказ
type Order struct {
	gorm.Model
	UserID       uint        `json:"user_id"`
	CustomerName string      `json:"customer_name"`
	Phone        string      `json:"phone"`
	Address      string      `json:"address"`
	Total        float64     `json:"total"`
	Status       string      `gorm:"default:'pending'" json:"status"`
	Items        []OrderItem `json:"items"`
}

// OrderItem — позиции заказа (связь с игрушкой)
type OrderItem struct {
	gorm.Model
	OrderID  uint    `json:"order_id"`
	ToyID    uint    `json:"toy_id"`
	ToyName  string  `json:"toy_name"`
	Price    float64 `json:"price"`
	Quantity int     `json:"quantity"`
}
