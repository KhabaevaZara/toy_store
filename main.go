package main

import (
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// Toy — модель игрушки. GORM автоматически создаст таблицу `toys`.
type Toy struct {
	gorm.Model
	Name        string  `json:"name" binding:"required"`
	Description string  `json:"description"`
	Price       float64 `json:"price" binding:"required,gt=0"`
	Stock       int     `json:"stock" binding:"gte=0"`
	AgeGroup    string  `json:"age_group"` // например, "3+", "6+"
	ImageURL    string  `json:"image_url"`
}

var db *gorm.DB

func initDB() {
	var err error
	// Для PostgreSQL замените строку ниже на:
	// dsn := "host=localhost user=postgres password=ваш_пароль dbname=toystore port=5432 sslmode=disable"
	// db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	db, err = gorm.Open(sqlite.Open("toys.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Не удалось подключиться к базе данных:", err)
	}

	// Автоматическая миграция: создаст таблицу, если её нет.
	err = db.AutoMigrate(&Toy{})
	if err != nil {
		log.Fatal("Ошибка миграции:", err)
	}

	// Добавим пару игрушек для примера, если таблица пуста.
	var count int64
	db.Model(&Toy{}).Count(&count)
	if count == 0 {
		seedToys := []Toy{
			{Name: "Плюшевый мишка", Description: "Мягкий и большой", Price: 1990, Stock: 10, AgeGroup: "0+", ImageURL: "https://placekitten.com/200/200"},
			{Name: "Конструктор LEGO", Description: "500 деталей", Price: 3490, Stock: 5, AgeGroup: "6+", ImageURL: "https://placekitten.com/201/200"},
			{Name: "Машинка на радиоуправлении", Description: "Скорость до 20 км/ч", Price: 2590, Stock: 8, AgeGroup: "3+", ImageURL: "https://placekitten.com/202/200"},
		}
		db.Create(&seedToys)
	}
}
