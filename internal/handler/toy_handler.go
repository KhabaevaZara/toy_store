package handler

import (
	"net/http"
	"strconv"
	"toy-store/internal/models"
	"toy-store/internal/repository"

	"github.com/gin-gonic/gin"
)

func GetToys(c *gin.Context) {
	// Используем простой фильтр из вашего первого файла
	toys := repository.GetToys(c.Query("age"), c.DefaultQuery("sort", "price"))
	c.JSON(http.StatusOK, toys)
}

func GetToy(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}

	toy, err := repository.GetToyByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Игрушка не найдена"})
		return
	}
	c.JSON(http.StatusOK, toy)
}

func CreateToy(c *gin.Context) {
	var t models.Toy
	if err := c.ShouldBindJSON(&t); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	repository.CreateToy(&t)
	c.JSON(http.StatusCreated, t)
}

func UpdateToy(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}

	t, err := repository.GetToyByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Игрушка не найдена"})
		return
	}

	var in models.Toy
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	repository.UpdateToy(&t, in)
	c.JSON(http.StatusOK, t)
}

func DeleteToy(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}
	repository.DeleteToy(id)
	c.JSON(http.StatusOK, gin.H{"message": "Игрушка удалена"})
}
