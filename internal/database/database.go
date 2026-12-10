package database

import (
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"log"
	"toy-store/internal/models"
)

var DB *gorm.DB

func InitDB() {
	var err error
	DB, err = gorm.Open(sqlite.Open("toys.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Не удалось подключиться к базе данных:", err)
	}

	if err := DB.AutoMigrate(&models.Toy{}, &models.Order{}); err != nil {
		log.Fatal("Ошибка миграции:", err)
	}

	var count int64
	DB.Model(&models.Toy{}).Count(&count)
	if count == 0 {
		seed := []models.Toy{
			{Name: "Плюшевый мишка", Description: "Мягкий и большой", Price: 1990, Stock: 10, AgeGroup: "0+", ImageURL: "https://placekitten.com/300/300"},
			{Name: "Конструктор LEGO", Description: "500 деталей", Price: 3490, Stock: 5, AgeGroup: "6+", ImageURL: "https://placekitten.com/301/300"},
			{Name: "Машинка на радиоуправлении", Description: "Скорость до 20 км/ч", Price: 2590, Stock: 8, AgeGroup: "3+", ImageURL: "https://placekitten.com/302/300"},
			{Name: "Кукла «Алиса»", Description: "С аксессуарами", Price: 1490, Stock: 15, AgeGroup: "3+", ImageURL: "https://placekitten.com/303/300"},
			{Name: "Настольная игра «Весёлые клетки»", Description: "Для всей семьи, 2-4 игрока", Price: 1290, Stock: 12, AgeGroup: "6+", ImageURL: "https://placekitten.com/304/300"},
		}
		DB.Create(&seed)
	}
}
