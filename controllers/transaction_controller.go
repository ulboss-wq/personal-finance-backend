package controllers

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"personal-finance-backend/config"
	"personal-finance-backend/models"
	"gorm.io/gorm"
)

func CreateTransaction(c *gin.Context) {
	var transaction models.Transaction

	if err := c.ShouldBindJSON(&transaction); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	config.DB.Create(&transaction)
	c.JSON(http.StatusOK, transaction)
}

func GetTransactions(c *gin.Context) {
	var transactions []models.Transaction
	config.DB.Find(&transactions)
	c.JSON(http.StatusOK, transactions)
}

func GetTransaction(c *gin.Context) {
	id := c.Param("id")
	var transaction models.Transaction

	if err := config.DB.First(&transaction, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Not found"})
		return
	}

	c.JSON(http.StatusOK, transaction)
}

func UpdateTransaction(c *gin.Context) {
	id := c.Param("id")
	var transaction models.Transaction

	config.DB.First(&transaction, id)

	var input models.Transaction
	c.ShouldBindJSON(&input)

	transaction.Title = input.Title
	transaction.Amount = input.Amount
	transaction.Type = input.Type
	transaction.Description = input.Description

	config.DB.Save(&transaction)
	c.JSON(http.StatusOK, transaction)
}

func DeleteTransaction(c *gin.Context) {
	id := c.Param("id")
	config.DB.Delete(&models.Transaction{}, id)
	c.JSON(http.StatusOK, gin.H{"message": "Deleted"})
}

func GetIncome(c *gin.Context) {
	var transactions []models.Transaction
	config.DB.Where("type = ?", "income").Find(&transactions)
	c.JSON(http.StatusOK, transactions)
}

func GetExpenses(c *gin.Context) {
	var transactions []models.Transaction
	config.DB.Where("type = ?", "expense").Find(&transactions)
	c.JSON(http.StatusOK, transactions)
}

func GetBalance(c *gin.Context) {
	var income float64
	var expense float64

	config.DB.Model(&models.Transaction{}).
		Where("type = ?", "income").
		Select("sum(amount)").Scan(&income)

	config.DB.Model(&models.Transaction{}).
		Where("type = ?", "expense").
		Select("sum(amount)").Scan(&expense)

	c.JSON(http.StatusOK, gin.H{
		"balance": income - expense,
	})
}

func CountTransactions(c *gin.Context) {
	var count int64
	config.DB.Model(&models.Transaction{}).Count(&count)
	c.JSON(http.StatusOK, gin.H{"count": count})
}

func DeleteAll(c *gin.Context) {
	config.DB.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(&models.Transaction{})
	c.JSON(http.StatusOK, gin.H{"message": "All deleted"})
}