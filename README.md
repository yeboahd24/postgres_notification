# PostgreSQL Real-Time Notifications POC

A proof-of-concept application demonstrating real-time notifications using PostgreSQL's LISTEN/NOTIFY feature with Server-Sent Events (SSE) in Go.

## Features

- **Real-time notifications** via PostgreSQL LISTEN/NOTIFY
- **Server-Sent Events (SSE)** for web client communication
- **Database triggers** for automatic notifications on data changes
- **Manual triggers** for custom notifications
- **Web UI** for testing and monitoring events
- **Docker containerization** for easy deployment

## Architecture

```
┌─────────────────┐    ┌──────────────────┐    ┌─────────────────┐
│   Web Client    │◄──►│   Go API Server  │◄──►│   PostgreSQL    │
│   (Browser)     │    │                  │    │   Database      │
│                 │    │  ┌─────────────┐ │    │                 │
│  - SSE Client   │    │  │ Notification│ │    │  - LISTEN/      │
│  - Event UI     │    │  │    Hub      │ │    │    NOTIFY       │
│                 │    │  └─────────────┘ │    │  - Triggers     │
└─────────────────┘    └──────────────────┘    └─────────────────┘
```

## Quick Start

### Prerequisites

- Docker & Docker Compose
- Go 1.21+ (for local development)

### Run with Docker

1. Clone the repository:
```bash
git clone <repository-url>
cd pg-notify-poc
```

2. Start the services:
```bash
docker-compose up --build
```

3. Open your browser and navigate to:
```
http://localhost:8080
```

The application will be available with:
- **Web UI**: http://localhost:8080
- **API**: http://localhost:8080/api
- **PostgreSQL**: localhost:5433

## API Endpoints

### Health & Stats
- `GET /health` - Health check
- `GET /stats` - Connection statistics

### Real-time Events
- `GET /sse` - Server-Sent Events stream

### Manual Triggers
- `POST /trigger/{channel}` - Send manual notification
  ```json
  {
    "message": "Custom notification",
    "data": "any additional data"
  }
  ```

### Data Operations (Auto-notify)
- `POST /api/users` - Create user (triggers notification)
  ```json
  {
    "name": "John Doe",
    "email": "john@example.com"
  }
  ```

- `POST /api/orders` - Create order (triggers notification)
  ```json
  {
    "user_id": 1,
    "amount": 99.99
  }
  ```

## Database Schema

### Tables
```sql
-- Users table
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    email VARCHAR(100) UNIQUE NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Orders table
CREATE TABLE orders (
    id SERIAL PRIMARY KEY,
    user_id INTEGER REFERENCES users(id),
    amount DECIMAL(10,2) NOT NULL,
    status VARCHAR(20) DEFAULT 'pending',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

### Triggers
Automatic triggers send notifications on INSERT operations:
- `users_events` - User creation notifications
- `orders_events` - Order creation notifications

## Configuration

Environment variables (see `.env.example`):

```env
# Database
DB_HOST=postgres
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=notifications
DB_SSL_MODE=disable

# Server
SERVER_PORT=8080
SERVER_READ_TIMEOUT=15s
SERVER_WRITE_TIMEOUT=15s
```

## Development

### Local Development Setup

1. Install dependencies:
```bash
go mod download
```

2. Start PostgreSQL:
```bash
docker-compose up postgres -d
```

3. Run migrations:
```bash
# Connect to database and run migration files
psql -h localhost -p 5433 -U postgres -d notifications -f migrations/001_create_tables.sql
psql -h localhost -p 5433 -U postgres -d notifications -f migrations/002_create_triggers.sql
```

4. Start the application:
```bash
go run cmd/api/main.go
```

### Project Structure

```
pg-notify-poc/
├── cmd/api/                 # Application entry point
├── internal/
│   ├── config/             # Configuration management
│   ├── database/           # Database connection & listener
│   ├── handler/            # HTTP handlers
│   ├── hub/                # Notification hub (pub/sub)
│   ├── middleware/         # Custom middleware
│   ├── model/              # Data models
│   ├── repository/         # Data access layer
│   ├── service/            # Business logic
│   └── server/             # HTTP server setup
├── web/static/             # Frontend assets
├── migrations/             # Database migrations
├── docker-compose.yml      # Docker services
├── Dockerfile             # Application container
└── README.md              # This file
```

## How It Works

1. **Database Triggers**: When data is inserted into `users` or `orders` tables, PostgreSQL triggers automatically send notifications via `pg_notify()`

2. **Database Listener**: The Go application maintains a dedicated PostgreSQL connection that listens for notifications on specific channels

3. **Notification Hub**: Received notifications are broadcast to all connected SSE clients through an in-memory hub

4. **Server-Sent Events**: Web clients maintain persistent connections to receive real-time updates

5. **Manual Triggers**: Additional notifications can be sent manually via API endpoints

## Testing

### Manual Testing via Web UI

1. Open http://localhost:8080
2. The page will automatically connect to the SSE stream
3. Use the forms to:
   - Send manual triggers
   - Create users (triggers database notification)
   - Create orders (triggers database notification)
4. Watch real-time events appear in the UI

### API Testing with curl

```bash
# Manual trigger
curl -X POST http://localhost:8080/trigger/system_events \
  -H "Content-Type: application/json" \
  -d '{"message": "Test notification"}'

# Create user
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{"name": "Jane Doe", "email": "jane@example.com"}'

# Create order
curl -X POST http://localhost:8080/api/orders \
  -H "Content-Type: application/json" \
  -d '{"user_id": 1, "amount": 149.99}'
```

## Monitoring

- **Connection Status**: Web UI shows SSE connection status
- **Client Count**: Number of connected SSE clients
- **Event Count**: Total events received by the client
- **Server Logs**: Docker logs show detailed notification flow

## Troubleshooting

### Common Issues

1. **SSE Connection Fails**
   - Check if the API server is running on port 8080
   - Verify no firewall blocking the connection

2. **Database Notifications Not Received**
   - Ensure database triggers are properly installed
   - Check database listener is connected
   - Verify channel names match between triggers and listener

3. **Docker Issues**
   - Ensure ports 8080 and 5433 are available
   - Check Docker logs: `docker-compose logs`

### Debug Mode

Enable detailed logging by checking browser console for SSE events and server logs for notification flow.

## License

This is a proof-of-concept project for demonstration purposes.