# Trading Dashboard Backend

## Setup

1. Install dependencies:
```bash
go mod download
```

2. Run the server:
```bash
go run cmd/server/main.go
```

The server will start on `http://localhost:8080`

## API Endpoints

### Authentication
- POST `/api/auth/login` - Login (demo/demo123)
- POST `/api/auth/register` - Register new user

### Protected Endpoints (require Bearer token)
- GET `/api/prices` - Get current stock prices
- POST `/api/orders` - Create new order
- GET `/api/orders` - Get user's orders

### WebSocket
- WS `/ws` - Real-time price updates
