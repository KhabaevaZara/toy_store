package repository

import (
	"toy-store/internal/database"
	"toy-store/internal/models"
)

func GetToys(age, sort string) []models.Toy {
	var toys []models.Toy
	query := database.DB

	if age != "" {
		query = query.Where("age_group = ?", age)
	}
	if sort == "name" {
		query = query.Order("name asc")
	} else {
		query = query.Order("price asc")
	}
	query.Find(&toys)
	return toys
}

func GetToyByID(id int) (models.Toy, error) {
	var toy models.Toy
	err := database.DB.First(&toy, id).Error
	return toy, err
}

func CreateToy(t *models.Toy) {
	database.DB.Create(t)
}

func UpdateToy(t *models.Toy, in models.Toy) {
	database.DB.Model(t).Updates(models.Toy{
		Name:        in.Name,
		Description: in.Description,
		Price:       in.Price,
		Stock:       in.Stock,
		AgeGroup:    in.AgeGroup,
		ImageURL:    in.ImageURL,
	})
}

func DeleteToy(id int) {
	database.DB.Delete(&models.Toy{}, id)
}
