package websocket

import (
	"encoding/json"
	"log"
	"trading-dashboard/internal/services"
)

type Hub struct {
	clients      map[*Client]bool
	broadcast    chan []byte
	register     chan *Client
	unregister   chan *Client
	priceService *services.PriceService
}

func NewHub(priceService *services.PriceService) *Hub {
	return &Hub{
		broadcast:    make(chan []byte),
		register:     make(chan *Client),
		unregister:   make(chan *Client),
		clients:      make(map[*Client]bool),
		priceService: priceService,
	}
}

func (h *Hub) Run() {
	priceUpdates := h.priceService.Subscribe()
	
	for {
		select {
		case client := <-h.register:
			h.clients[client] = true
			log.Printf("Client connected. Total: %d", len(h.clients))
			
		case client := <-h.unregister:
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
				log.Printf("Client disconnected. Total: %d", len(h.clients))
			}
			
		case message := <-h.broadcast:
			for client := range h.clients {
				select {
				case client.send <- message:
				default:
					close(client.send)
					delete(h.clients, client)
				}
			}
			
		case prices := <-priceUpdates:
			data, err := json.Marshal(prices)
			if err != nil {
				log.Printf("Error marshaling prices: %v", err)
				continue
			}
			
			for client := range h.clients {
				select {
				case client.send <- data:
				default:
					close(client.send)
					delete(h.clients, client)
				}
			}
		}
	}
}
