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
		log.Fatal("Ошибка подключения к БД:", err)
	}

	// Миграция всех таблиц
	err = DB.AutoMigrate(
		&models.User{},
		&models.Category{},
		&models.Toy{},
		&models.Review{},
		&models.Order{},
		&models.OrderItem{},
	)
	if err != nil {
		log.Fatal("Ошибка миграции:", err)
	}

	SeedData()
}

func SeedData() {
	var count int64
	DB.Model(&models.Category{}).Count(&count)
	if count > 0 {
		return
	}

	// Создаем категории
	catSoft := models.Category{Name: "Мягкие игрушки", Slug: "soft"}
	catLego := models.Category{Name: "Конструкторы", Slug: "lego"}
	DB.Create(&catSoft)
	DB.Create(&catLego)

	// Создаем админа
	DB.Create(&models.User{Name: "Admin", Email: "admin@toy.ru", Password: "admin123", Role: "admin"})

	// Игрушки
	toys := []models.Toy{
		{Name: "Плюшевый мишка", Price: 1990, Stock: 10, AgeGroup: "0+", CategoryID: catSoft.ID},
		{Name: "LEGO City", Price: 3490, Stock: 5, AgeGroup: "6+", CategoryID: catLego.ID},
	}
	DB.Create(&toys)

	// Отзывы
	DB.Create(&models.Review{ToyID: toys[0].ID, UserName: "Анна", Rating: 5, Comment: "Очень мягкий!"})
}
