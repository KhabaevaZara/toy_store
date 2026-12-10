package repository

import (
	"toy-store/internal/database"
	"toy-store/internal/models"
)

type ToyFilter struct {
	CategoryID uint
	AgeGroup   string
	Search     string
	MinPrice   float64
	MaxPrice   float64
	Page       int
	Limit      int
}

func GetToysFiltered(filter ToyFilter) ([]models.Toy, int64) {
	var toys []models.Toy
	var total int64

	query := database.DB.Model(&models.Toy{})

	if filter.CategoryID > 0 {
		query = query.Where("category_id = ?", filter.CategoryID)
	}
	if filter.AgeGroup != "" {
		query = query.Where("age_group = ?", filter.AgeGroup)
	}
	if filter.Search != "" {
		query = query.Where("name LIKE ? OR description LIKE ?", "%"+filter.Search+"%", "%"+filter.Search+"%")
	}
	if filter.MinPrice > 0 {
		query = query.Where("price >= ?", filter.MinPrice)
	}
	if filter.MaxPrice > 0 {
		query = query.Where("price <= ?", filter.MaxPrice)
	}

	query.Count(&total)

	// Пагинация
	offset := (filter.Page - 1) * filter.Limit
	query.Offset(offset).Limit(filter.Limit).Order("price asc")

	// Загружаем категорию (JOIN)
	query.Preload("Category").Find(&toys)

	return toys, total
}

func GetToyByID(id uint) (models.Toy, error) {
	var toy models.Toy
	// Загружаем и категорию, и отзывы
	err := database.DB.Preload("Category").Preload("Reviews").First(&toy, id).Error
	return toy, err
}
