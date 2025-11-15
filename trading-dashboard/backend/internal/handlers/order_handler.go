package handlers

import (
	"net/http"
	"trading-dashboard/internal/models"
	"trading-dashboard/internal/services"

	"github.com/gin-gonic/gin"
)

func CreateOrder(orderService *services.OrderService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req models.OrderRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		
		username, _ := c.Get("username")
		order, err := orderService.CreateOrder(req, username.(string))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		
		c.JSON(http.StatusCreated, order)
	}
}

func GetOrders(orderService *services.OrderService) gin.HandlerFunc {
	return func(c *gin.Context) {
		username, _ := c.Get("username")
		orders := orderService.GetOrders(username.(string))
		c.JSON(http.StatusOK, orders)
	}
}
