package handler

import (
	"errors"
	"net/http"
	"toy-store/internal/database"
	"toy-store/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type OrderRequest struct {
	CustomerName string `json:"customer_name" binding:"required"`
	Phone        string `json:"phone" binding:"required"`
	Address      string `json:"address" binding:"required"`
	Items        []struct {
		ToyID    uint `json:"toy_id" binding:"required"`
		Quantity int  `json:"quantity" binding:"required,gt=0"`
	} `json:"items" binding:"required,dive"`
}

func CreateOrder(c *gin.Context) {
	var req OrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var total float64
	// Модель Order в вашей структуре использует строку для Items
	// Если вы оставили её как в models.go — используем её.
	order := models.Order{
		CustomerName: req.CustomerName,
		Phone:        req.Phone,
		Address:      req.Address,
	}

	// Запускаем транзакцию для безопасного списания товаров
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		for _, item := range req.Items {
			var toy models.Toy

			// Блокируем строку в БД для предотвращения гонки данных
			if err := tx.Set("gorm:query_option", "FOR UPDATE").First(&toy, item.ToyID).Error; err != nil {
				return err
			}

			if toy.Stock < item.Quantity {
				return errors.New("недостаточно товара: " + toy.Name)
			}

			// Вычитаем остаток
			tx.Model(&toy).Update("stock", gorm.Expr("stock - ?", item.Quantity))

			total += toy.Price * float64(item.Quantity)
		}

		order.Total = total
		return tx.Create(&order).Error
	})

	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"order_id": order.ID,
		"total":    total,
		"message":  "Заказ успешно оформлен",
	})
}
