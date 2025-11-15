package services

import (
	"fmt"
	"sync"
	"time"
	"trading-dashboard/internal/models"

	"github.com/google/uuid"
)

type OrderService struct {
	orders []models.Order
	mu     sync.RWMutex
}

func NewOrderService() *OrderService {
	return &OrderService{
		orders: make([]models.Order, 0),
	}
}

func (os *OrderService) CreateOrder(req models.OrderRequest, username string) (*models.Order, error) {
	os.mu.Lock()
	defer os.mu.Unlock()
	
	if req.Side != "buy" && req.Side != "sell" {
		return nil, fmt.Errorf("invalid side: must be 'buy' or 'sell'")
	}
	
	order := models.Order{
		ID:        uuid.New().String(),
		Symbol:    req.Symbol,
		Side:      req.Side,
		Quantity:  req.Quantity,
		Price:     req.Price,
		Status:    "filled",
		CreatedAt: time.Now(),
		Username:  username,
	}
	
	os.orders = append(os.orders, order)
	return &order, nil
}

func (os *OrderService) GetOrders(username string) []models.Order {
	os.mu.RLock()
	defer os.mu.RUnlock()
	
	userOrders := make([]models.Order, 0)
	for _, order := range os.orders {
		if order.Username == username {
			userOrders = append(userOrders, order)
		}
	}
	return userOrders
}
