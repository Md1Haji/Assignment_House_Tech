package handlers

import (
	"net/http"
	"trading-dashboard/internal/services"

	"github.com/gin-gonic/gin"
)

func GetPrices(priceService *services.PriceService) gin.HandlerFunc {
	return func(c *gin.Context) {
		prices := priceService.GetAllPrices()
		c.JSON(http.StatusOK, prices)
	}
}
