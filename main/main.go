package main

import (
	"github.com/gin-gonic/gin"
	"personal-finance-backend/config"
	"personal-finance-backend/models"
	"personal-finance-backend/routes"
)

func main() {
	r := gin.Default()

	config.ConnectDB()

	config.DB.AutoMigrate(&models.Transaction{})

	routes.SetupRoutes(r)

	r.Run(":8080")
}	