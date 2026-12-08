package main

import (
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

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

	err = db.AutoMigrate(&Toy{})
	if err != nil {
		log.Fatal("Ошибка миграции:", err)
	}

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

func getToys(c *gin.Context) {
	var toys []Toy
	query := db

	if age := c.Query("age"); age != "" {
		query = query.Where("age_group = ?", age)
	}

	sort := c.DefaultQuery("sort", "price")
	if sort == "name" {
		query = query.Order("name asc")
	} else {
		query = query.Order("price asc")
	}

	query.Find(&toys)
	c.JSON(http.StatusOK, toys)
}

func getToy(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}

	var toy Toy
	if result := db.First(&toy, id); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Игрушка не найдена"})
		return
	}
	c.JSON(http.StatusOK, toy)
}

func createToy(c *gin.Context) {
	var newToy Toy
	if err := c.ShouldBindJSON(&newToy); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	db.Create(&newToy)
	c.JSON(http.StatusCreated, newToy)
}

func updateToy(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}

	var toy Toy
	if result := db.First(&toy, id); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Игрушка не найдена"})
		return
	}

	var input Toy
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	db.Model(&toy).Updates(Toy{
		Name:        input.Name,
		Description: input.Description,
		Price:       input.Price,
		Stock:       input.Stock,
		AgeGroup:    input.AgeGroup,
		ImageURL:    input.ImageURL,
	})
	c.JSON(http.StatusOK, toy)
}

func deleteToy(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}

	if result := db.Delete(&Toy{}, id); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка удаления"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Игрушка удалена"})
}

func serveIndex(c *gin.Context) {
	c.HTML(http.StatusOK, "index.html", nil)
}

func serveAdmin(c *gin.Context) {
	c.HTML(http.StatusOK, "admin.html", nil)
}

func main() {
	initDB()

	r := gin.Default()
	r.LoadHTMLGlob("templates/*")
	r.GET("/", serveIndex)
	r.GET("/admin", serveAdmin)

	api := r.Group("/api")
	{
		api.GET("/toys", getToys)
		api.GET("/toys/:id", getToy)
		api.POST("/toys", createToy)
		api.PUT("/toys/:id", updateToy)
		api.DELETE("/toys/:id", deleteToy)
	}

	log.Println("Сервер запущен на http://localhost:8080")
	r.Run(":8080")
}
