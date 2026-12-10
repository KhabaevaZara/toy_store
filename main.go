package main

import (
	"github.com/gin-gonic/gin"
	"log"
	"net/http"
	"toy-store/internal/database"
	"toy-store/internal/handler"
	"toy-store/internal/middleware"
)

func servePage(page string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.HTML(http.StatusOK, page, nil)
	}
}

func main() {
	database.InitDB()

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

		api.GET("/toys", handler.GetToys)

		api.GET("/toys/:id", handler.GetToy)
		api.POST("/orders", handler.CreateOrder)

		admin := api.Group("/admin")
		admin.Use(middleware.AuthRequired("admin"))
		{
			admin.POST("/toys", handler.CreateToy)
			admin.PUT("/toys/:id", handler.UpdateToy)
			admin.DELETE("/toys/:id", handler.DeleteToy)
		}
	}

	log.Println("Сервер запущен на http://localhost:8080")
	r.Run(":8080")
}
