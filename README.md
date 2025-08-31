# Order Simulate - Trading Order Management System

A Go-based trading order simulation system built with Domain Driven Design (DDD) architecture, featuring WebSocket real-time updates and RESTful API.

## Features

- **Domain Driven Design (DDD) Architecture**
- **WebSocket Support** for real-time order updates
- **RESTful API** for order and market management
- **In-memory Database** (easily extendable to SQL databases)
- **Order Book Management**
- **Market Data Simulation**
- **User Balance Management**
- **Comprehensive Logging** with Zap
- **Graceful Shutdown**

## Architecture

The project follows Domain Driven Design principles with the following layers:

```
├── cmd/server/              # Application entry point
├── internal/
│   ├── domain/              # Domain layer (entities, repositories, services)
│   │   ├── entity/          # Domain entities
│   │   ├── repository/      # Repository interfaces
│   │   └── service/         # Domain services
│   ├── infrastructure/      # Infrastructure layer
│   │   ├── database/        # Database implementations
│   │   ├── websocket/       # WebSocket infrastructure
│   │   └── config/          # Configuration management
│   ├── application/         # Application layer
│   │   ├── usecase/         # Use cases
│   │   └── dto/             # Data transfer objects
│   └── interface/           # Interface layer
│       ├── http/            # HTTP handlers
│       └── websocket/       # WebSocket handlers
├── pkg/                     # Shared packages
│   ├── middleware/          # HTTP middleware
│   └── utils/               # Utilities
└── configs/                 # Configuration files
```

## Getting Started

### Prerequisites

- Go 1.24.1 or later
- Git

### Installation

1. Clone the repository:

```bash
git clone <repository-url>
cd order-simulate
```

2. Install dependencies:

```bash
go mod download
```

3. Copy the example configuration:

```bash
cp configs/config.example.env .env
```

4. Run the server:

```bash
go run cmd/server/main.go
```

The server will start on `http://localhost:8080` by default.

## API Endpoints

### Health Check

- `GET /health` - Server health check

### Orders

- `POST /api/v1/orders` - Create a new order
- `GET /api/v1/orders/history` - Get order history
- `GET /api/v1/orders/book/:symbol` - Get order book for symbol
- `GET /api/v1/orders/:id` - Get order by ID
- `DELETE /api/v1/orders/:id` - Cancel order

### Markets

- `POST /api/v1/markets` - Create a new market
- `GET /api/v1/markets` - Get all markets
- `GET /api/v1/markets/active` - Get active markets
- `GET /api/v1/markets/:symbol` - Get market by symbol
- `PUT /api/v1/markets/:symbol/price` - Update market price

### WebSocket

- `GET /ws` - WebSocket connection endpoint
- `GET /ws/health` - WebSocket health check

## WebSocket Usage

Connect to the WebSocket endpoint:

```javascript
const ws = new WebSocket("ws://localhost:8080/ws?user_id=your-user-id");

// Subscribe to channels
ws.send(
  JSON.stringify({
    type: "subscribe",
    channel: "market_BTCUSDT",
  })
);

// Listen for messages
ws.onmessage = function (event) {
  const data = JSON.parse(event.data);
  console.log("Received:", data);
};
```

### Available Channels

- `market_{symbol}` - Market data updates for specific symbol
- `orderbook_{symbol}` - Order book updates for specific symbol
- `tickers` - All ticker updates
- `markets` - Market list updates

## Example Requests

### Create Order

```bash
curl -X POST http://localhost:8080/api/v1/orders \
  -H "Content-Type: application/json" \
  -d '{
    "symbol": "BTCUSDT",
    "side": "buy",
    "type": "limit",
    "quantity": 0.1,
    "price": 45000.0,
    "user_id": "test-user-id"
  }'
```

### Create Market

```bash
curl -X POST http://localhost:8080/api/v1/markets \
  -H "Content-Type: application/json" \
  -d '{
    "symbol": "BTCUSDT",
    "base_asset": "BTC",
    "quote_asset": "USDT",
    "min_quantity": 0.001,
    "min_price": 0.01
  }'
```

### Update Market Price

```bash
curl -X PUT http://localhost:8080/api/v1/markets/BTCUSDT/price \
  -H "Content-Type: application/json" \
  -d '{
    "price": 46000.0,
    "volume": 1.5
  }'
```

## Configuration

The application can be configured using environment variables or a `.env` file:

| Variable        | Description                          | Default     |
| --------------- | ------------------------------------ | ----------- |
| `SERVER_HOST`   | Server host                          | `localhost` |
| `SERVER_PORT`   | Server port                          | `8080`      |
| `LOG_LEVEL`     | Log level (debug, info, warn, error) | `info`      |
| `LOG_FORMAT`    | Log format (json, console)           | `json`      |
| `DATABASE_TYPE` | Database type                        | `memory`    |

## Development

### Running Tests

```bash
go test ./...
```

### Building

```bash
go build -o bin/server cmd/server/main.go
```

### Docker Support (Future Enhancement)

```bash
# Build image
docker build -t order-simulate .

# Run container
docker run -p 8080:8080 order-simulate
```

## Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Roadmap

- [ ] Database persistence (PostgreSQL, MySQL)
- [ ] Authentication and authorization
- [ ] Order matching engine improvements
- [ ] Rate limiting
- [ ] Metrics and monitoring
- [ ] Docker containerization
- [ ] Kubernetes deployment
- [ ] Trading strategies simulation
- [ ] Historical data support
- [ ] Performance optimizations
