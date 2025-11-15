package services

import (
	"math/rand"
	"sync"
	"time"
	"trading-dashboard/internal/models"
)

type PriceService struct {
	stocks map[string]*models.Stock
	mu     sync.RWMutex
	subscribers []chan map[string]*models.Stock
}

func NewPriceService() *PriceService {
	ps := &PriceService{
		stocks: make(map[string]*models.Stock),
		subscribers: make([]chan map[string]*models.Stock, 0),
	}
	
	// Initialize stocks with base prices
	symbols := []string{"AAPL", "TSLA", "AMZN", "INFY", "TCS"}
	basePrices := map[string]float64{
		"AAPL": 175.50,
		"TSLA": 242.80,
		"AMZN": 145.30,
		"INFY": 1450.75,
		"TCS":  3680.50,
	}
	
	for _, symbol := range symbols {
		ps.stocks[symbol] = &models.Stock{
			Symbol:     symbol,
			Price:      basePrices[symbol],
			Change:     0,
			ChangePercent: 0,
			Volume:     rand.Int63n(1000000) + 500000,
			LastUpdate: time.Now(),
		}
	}
	
	return ps
}

func (ps *PriceService) GetAllPrices() map[string]*models.Stock {
	ps.mu.RLock()
	defer ps.mu.RUnlock()
	
	// Create a copy
	result := make(map[string]*models.Stock)
	for k, v := range ps.stocks {
		stockCopy := *v
		result[k] = &stockCopy
	}
	return result
}

func (ps *PriceService) StartPriceUpdates() {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	
	for range ticker.C {
		ps.updatePrices()
	}
}

func (ps *PriceService) updatePrices() {
	ps.mu.Lock()
	
	for symbol, stock := range ps.stocks {
		oldPrice := stock.Price
		
		// Random price change between -2% and +2%
		changePercent := (rand.Float64()*4 - 2) / 100
		newPrice := oldPrice * (1 + changePercent)
		
		// Ensure price stays positive
		if newPrice < 1 {
			newPrice = 1
		}
		
		change := newPrice - oldPrice
		
		ps.stocks[symbol].Price = newPrice
		ps.stocks[symbol].Change = change
		ps.stocks[symbol].ChangePercent = changePercent * 100
		ps.stocks[symbol].Volume += rand.Int63n(100000)
		ps.stocks[symbol].LastUpdate = time.Now()
	}
	
	// Create snapshot for subscribers
	snapshot := make(map[string]*models.Stock)
	for k, v := range ps.stocks {
		stockCopy := *v
		snapshot[k] = &stockCopy
	}
	
	ps.mu.Unlock()
	
	// Notify subscribers
	ps.notifySubscribers(snapshot)
}

func (ps *PriceService) Subscribe() chan map[string]*models.Stock {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	
	ch := make(chan map[string]*models.Stock, 10)
	ps.subscribers = append(ps.subscribers, ch)
	return ch
}

func (ps *PriceService) notifySubscribers(snapshot map[string]*models.Stock) {
	ps.mu.RLock()
	defer ps.mu.RUnlock()
	
	for _, ch := range ps.subscribers {
		select {
		case ch <- snapshot:
		default:
			// Skip if channel is full
		}
	}
}
