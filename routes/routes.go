package routes

import (
	"github.com/gin-gonic/gin"
	"personal-finance-backend/controllers"
)

func SetupRoutes(r *gin.Engine) {

	api := r.Group("/api")

	api.POST("/transactions", controllers.CreateTransaction)
	api.GET("/transactions", controllers.GetTransactions)
	api.GET("/transactions/:id", controllers.GetTransaction)
	api.PUT("/transactions/:id", controllers.UpdateTransaction)
	api.DELETE("/transactions/:id", controllers.DeleteTransaction)

	api.GET("/income", controllers.GetIncome)
	api.GET("/expenses", controllers.GetExpenses)
	api.GET("/balance", controllers.GetBalance)
	api.GET("/count", controllers.CountTransactions)
	api.DELETE("/transactions", controllers.DeleteAll)


	api.POST("/register", controllers.Register)
	api.POST("/login", controllers.Login)

	auth := api.Group("/")
	auth.Use(middleware.AuthMiddleware())

	auth.POST("/transactions", controllers.CreateTransaction)
	auth.GET("/transactions", controllers.GetTransactions)
}