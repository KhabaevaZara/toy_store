package main

import (
	"encoding/json"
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

var db *gorm.DB

func initDB() {
	var err error
	db, err = gorm.Open(sqlite.Open("toys.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Не удалось подключиться к базе данных:", err)
	}
	if err := db.AutoMigrate(&Toy{}, &Order{}); err != nil {
		log.Fatal("Ошибка миграции:", err)
	}

	var count int64
	db.Model(&Toy{}).Count(&count)
	if count == 0 {
		seed := []Toy{
			{Name: "Плюшевый мишка", Description: "Мягкий и большой", Price: 1990, Stock: 10, AgeGroup: "0+", ImageURL: "https://placekitten.com/300/300"},
			{Name: "Конструктор LEGO", Description: "500 деталей", Price: 3490, Stock: 5, AgeGroup: "6+", ImageURL: "https://placekitten.com/301/300"},
			{Name: "Машинка на радиоуправлении", Description: "Скорость до 20 км/ч", Price: 2590, Stock: 8, AgeGroup: "3+", ImageURL: "https://placekitten.com/302/300"},
			{Name: "Кукла «Алиса»", Description: "С аксессуарами", Price: 1490, Stock: 15, AgeGroup: "3+", ImageURL: "https://placekitten.com/303/300"},
			{Name: "Настольная игра «Весёлые клетки»", Description: "Для всей семьи, 2-4 игрока", Price: 1290, Stock: 12, AgeGroup: "6+", ImageURL: "https://placekitten.com/304/300"},
		}
		db.Create(&seed)
	}
}

func getToys(c *gin.Context) {
	var toys []Toy
	query := db
	if age := c.Query("age"); age != "" {
		query = query.Where("age_group = ?", age)
	}
	if sort := c.DefaultQuery("sort", "price"); sort == "name" {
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
	var t Toy
	if err := c.ShouldBindJSON(&t); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	db.Create(&t)
	c.JSON(http.StatusCreated, t)
}

func updateToy(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}
	var t Toy
	if result := db.First(&t, id); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Игрушка не найдена"})
		return
	}
	var in Toy
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	db.Model(&t).Updates(Toy{
		Name:        in.Name,
		Description: in.Description,
		Price:       in.Price,
		Stock:       in.Stock,
		AgeGroup:    in.AgeGroup,
		ImageURL:    in.ImageURL,
	})
	c.JSON(http.StatusOK, t)
}

func deleteToy(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}
	db.Delete(&Toy{}, id)
	c.JSON(http.StatusOK, gin.H{"message": "Игрушка удалена"})
}

func createOrder(c *gin.Context) {
	var req struct {
		CustomerName string      `json:"customer_name" binding:"required"`
		Phone        string      `json:"phone" binding:"required"`
		Email        string      `json:"email"`
		Address      string      `json:"address"`
		Items        []OrderItem `json:"items" binding:"required,min=1"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var total float64
	for _, item := range req.Items {
		total += item.Price * float64(item.Quantity)
	}
	itemsJSON, _ := json.Marshal(req.Items)

	order := Order{
		CustomerName: req.CustomerName,
		Phone:        req.Phone,
		Email:        req.Email,
		Address:      req.Address,
		Total:        total,
		Items:        string(itemsJSON),
	}
	db.Create(&order)

	for _, item := range req.Items {
		db.Model(&Toy{}).Where("id = ? AND stock >= ?", item.ToyID, item.Quantity).
			UpdateColumn("stock", gorm.Expr("stock - ?", item.Quantity))
	}

	c.JSON(http.StatusCreated, gin.H{
		"order_id": order.ID,
		"total":    total,
		"message":  "Заказ успешно оформлен",
	})
}

func servePage(page string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.HTML(http.StatusOK, page, nil)
	}
}

func main() {
	initDB()

	r := gin.Default()
	r.LoadHTMLGlob("templates/*")
	r.Static("/static", "./static")

	r.GET("/", servePage("index.html"))
	r.GET("/about", servePage("about.html"))
	r.GET("/contacts", servePage("contacts.html"))
	r.GET("/cart", servePage("cart.html"))
	r.GET("/admin", servePage("admin.html"))

	api := r.Group("/api")
	{
		api.GET("/toys", getToys)
		api.GET("/toys/:id", getToy)
		api.POST("/toys", createToy)
		api.PUT("/toys/:id", updateToy)
		api.DELETE("/toys/:id", deleteToy)
		api.POST("/orders", createOrder)
	}

	log.Println("Сервер запущен на http://localhost:8080")
	r.Run(":8080")
}
