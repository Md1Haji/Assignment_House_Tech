package main

import (
	"log"
	"trading-dashboard/internal/handlers"
	"trading-dashboard/internal/middleware"
	"trading-dashboard/internal/services"
	"trading-dashboard/internal/websocket"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// CORS configuration
	config := cors.DefaultConfig()
	config.AllowOrigins = []string{"http://localhost:3000"}
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Authorization"}
	r.Use(cors.New(config))

	// Initialize services
	priceService := services.NewPriceService()
	orderService := services.NewOrderService()
	authService := services.NewAuthService()

	// Start price update goroutine
	go priceService.StartPriceUpdates()

	// Initialize WebSocket hub
	hub := websocket.NewHub(priceService)
	go hub.Run()

	// Public routes
	r.POST("/api/auth/login", handlers.Login(authService))
	r.POST("/api/auth/register", handlers.Register(authService))

	// Protected routes
	protected := r.Group("/api")
	protected.Use(middleware.AuthMiddleware(authService))
	{
		protected.GET("/prices", handlers.GetPrices(priceService))
		protected.POST("/orders", handlers.CreateOrder(orderService))
		protected.GET("/orders", handlers.GetOrders(orderService))
	}

	// WebSocket endpoint
	r.GET("/ws", func(c *gin.Context) {
		websocket.ServeWs(hub, c.Writer, c.Request)
	})

	log.Println("🚀 Server starting on :8080")
	r.Run(":8080")
}
