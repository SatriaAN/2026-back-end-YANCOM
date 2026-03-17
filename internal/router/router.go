package router

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"vue-golang-backend/internal/handler"
	"vue-golang-backend/internal/middleware"
)

// Setup initializes and returns a Gin router with all routes configured
func Setup() *gin.Engine {
	r := gin.Default()

	// CORS configuration - allows Vue frontend to communicate with backend
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "http://localhost:5174"}, // Vue dev servers
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
	}))

	// API routes
	api := r.Group("/api")
	{
		// Public Routes
		api.GET("/health", handler.HealthCheck)
		api.POST("/auth/login", handler.Login)
		api.POST("/auth/register", handler.Register) // Still public for now as per v1 plan
		api.GET("/public/items", handler.GetPublicItems)

		// Protected Routes
		protected := api.Group("")
		protected.Use(middleware.AuthRequired())
		{
			protected.GET("/auth/me", handler.GetMe)
			protected.POST("/auth/change-password", handler.ChangePassword)

			// Items API
			protected.GET("/items", handler.GetItems)
			protected.POST("/items", handler.CreateItem)
			protected.GET("/items/:id", handler.GetItem)
			protected.PUT("/items/:id", handler.UpdateItem)
			protected.DELETE("/items/:id", handler.DeleteItem)

			// Transactions API
			protected.GET("/transactions", handler.GetTransactions)
			protected.POST("/transactions", handler.CreateTransaction)

			// Dashboard Stats API
			protected.GET("/dashboard/stats", handler.GetDashboardStats)
		}
	}

	return r
}
