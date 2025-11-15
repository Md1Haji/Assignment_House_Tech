package services

import (
	"errors"
	"sync"
	"time"
	"trading-dashboard/internal/models"

	"github.com/golang-jwt/jwt/v5"
)

var jwtSecret = []byte("your-secret-key-change-in-production")

type AuthService struct {
	users map[string]*models.User
	mu    sync.RWMutex
}

func NewAuthService() *AuthService {
	as := &AuthService{
		users: make(map[string]*models.User),
	}
	
	// Add a demo user
	as.users["demo"] = &models.User{
		Username: "demo",
		Password: "demo123",
		Email:    "demo@example.com",
	}
	
	return as
}

func (as *AuthService) Register(req models.RegisterRequest) error {
	as.mu.Lock()
	defer as.mu.Unlock()
	
	if _, exists := as.users[req.Username]; exists {
		return errors.New("username already exists")
	}
	
	as.users[req.Username] = &models.User{
		Username: req.Username,
		Password: req.Password, // In production, hash this!
		Email:    req.Email,
	}
	
	return nil
}

func (as *AuthService) Login(username, password string) (string, error) {
	as.mu.RLock()
	user, exists := as.users[username]
	as.mu.RUnlock()
	
	if !exists || user.Password != password {
		return "", errors.New("invalid credentials")
	}
	
	// Generate JWT
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"username": username,
		"exp":      time.Now().Add(24 * time.Hour).Unix(),
	})
	
	tokenString, err := token.SignedString(jwtSecret)
	if err != nil {
		return "", err
	}
	
	return tokenString, nil
}

func (as *AuthService) ValidateToken(tokenString string) (string, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return jwtSecret, nil
	})
	
	if err != nil || !token.Valid {
		return "", errors.New("invalid token")
	}
	
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return "", errors.New("invalid token claims")
	}
	
	username, ok := claims["username"].(string)
	if !ok {
		return "", errors.New("invalid username in token")
	}
	
	return username, nil
}
