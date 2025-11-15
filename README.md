# Trading Dashboard - Full Stack Application

A real-time trading dashboard built with Go (backend) and React (frontend).

## Features

### Backend (Golang)
- RESTful API with Gin framework
- WebSocket for real-time price updates
- JWT authentication
- In-memory order management
- Mock stock price simulation

### Frontend (React)
- Real-time price table with WebSocket
- Order placement form
- Order history
- JWT-based authentication
- Responsive design

## Quick Start

### Prerequisites
- Go 1.21 or higher
- Node.js 16 or higher
- npm or yarn

### Backend Setup

```bash
cd backend
go mod download
go run cmd/server/main.go
```

Server runs on `http://localhost:8080`

### Frontend Setup

```bash
cd frontend
npm install
npm start
```

App runs on `http://localhost:3000`

## Default Login

- Username: `demo`
- Password: `demo123`

## API Endpoints

### Authentication
- `POST /api/auth/login` - User login
- `POST /api/auth/register` - User registration

### Protected Endpoints (require Bearer token)
- `GET /api/prices` - Get current stock prices
- `POST /api/orders` - Create new order
- `GET /api/orders` - Get user orders

### WebSocket
- `WS /ws` - Real-time price updates

## Project Structure

```
trading-dashboard/
├── backend/
│   ├── cmd/server/          # Main application
│   ├── internal/
│   │   ├── handlers/        # HTTP handlers
│   │   ├── models/          # Data models
│   │   ├── services/        # Business logic
│   │   ├── middleware/      # Auth middleware
│   │   └── websocket/       # WebSocket hub
│   └── go.mod
└── frontend/
    ├── public/
    ├── src/
    │   ├── components/      # React components
    │   ├── contexts/        # React contexts
    │   ├── hooks/           # Custom hooks
    │   ├── services/        # API services
    │   └── styles/          # CSS files
    └── package.json
```

## Technologies Used

### Backend
- Gin Web Framework
- Gorilla WebSocket
- JWT for authentication

### Frontend
- React 18
- Axios for HTTP requests
- WebSocket API
- CSS3

## Development Notes

- Stock prices update every 2 seconds with random changes (-2% to +2%)
- Orders are stored in memory (not persisted)
- WebSocket connection is established on dashboard load
- All API routes except auth are protected with JWT

## Future Enhancements

- Database integration (PostgreSQL/MongoDB)
- Historical price charts
- Portfolio management
- Real market data integration
- Order book depth visualization
- Trading analytics
