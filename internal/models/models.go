package models

import (
	"gorm.io/gorm"
)

type Toy struct {
	gorm.Model
	Name        string  `json:"name" binding:"required"`
	Description string  `json:"description"`
	Price       float64 `json:"price" binding:"required,gt=0"`
	Stock       int     `json:"stock" binding:"gte=0"`
	AgeGroup    string  `json:"age_group"`
	ImageURL    string  `json:"image_url"`
}

type OrderItem struct {
	ToyID    uint    `json:"toy_id"`
	Name     string  `json:"name"`
	Price    float64 `json:"price"`
	Quantity int     `json:"quantity"`
}

type Order struct {
	gorm.Model
	CustomerName string  `json:"customer_name"`
	Phone        string  `json:"phone"`
	Email        string  `json:"email"`
	Address      string  `json:"address"`
	Total        float64 `json:"total"`
	Items        string  `gorm:"type:text" json:"items"`
}
