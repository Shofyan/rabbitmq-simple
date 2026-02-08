# PostgreSQL Pub/Sub System

A simple publish-subscribe messaging system built with Go and PostgreSQL. Messages are published to topics and stored in a PostgreSQL database, where consumers poll for new messages.

## Architecture

```
┌─────────────┐         ┌──────────────┐         ┌──────────────┐
│  Producer   │────────▶│  PostgreSQL  │◀────────│  Consumer    │
│  (HTTP API) │         │  (Database)  │         │  (Polling)   │
└─────────────┘         └──────────────┘         └──────────────┘
```

### Components

- **Producer**: HTTP service that publishes messages to topics
- **PostgreSQL**: Stores messages and tracks subscriber states
- **Consumer**: Polls the database for new messages on subscribed topics

## Prerequisites

- Docker and Docker Compose
- Go 1.21+ (for local development)
- PostgreSQL client tools (optional, for direct database access)

## Getting Started

### Using Docker Compose (Recommended)

1. **Start all services:**
   ```bash
   docker-compose up --build
   ```

   This will:
   - Start PostgreSQL with initial schema
   - Start the Producer service on `http://localhost:8080`
   - Start the Consumer service

2. **Verify services are running:**
   ```bash
   docker-compose ps
   ```

3. **Stop services:**
   ```bash
   docker-compose down
   ```

### Running Locally

If you prefer to run services locally:

1. **Start PostgreSQL:**
   ```bash
   docker run --name postgres-pubsub \
     -e POSTGRES_USER=pubsub_user \
     -e POSTGRES_PASSWORD=pubsub_pass \
     -e POSTGRES_DB=pubsub_db \
     -p 5432:5432 \
     postgres:15-alpine
   ```

2. **Initialize the database:**
   ```bash
   psql -h localhost -U pubsub_user -d pubsub_db -f init.sql
   ```

3. **Run Producer:**
   ```bash
   cd producer
   go mod tidy
   go run main.go
   ```

4. **Run Consumer (in another terminal):**
   ```bash
   cd consumer
   go mod tidy
   TOPIC=default CONSUMER_NAME=consumer-1 go run main.go
   ```

## API Usage

### Publishing a Message

**Endpoint:** `POST /publish`

**Request:**
```bash
curl -X POST http://localhost:8080/publish \
  -H "Content-Type: application/json" \
  -d '{
    "topic": "orders",
    "payload": "Order #123 created"
  }'
```

**Response:**
```json
{
  "status": "published"
}
```

### Example Workflow

1. **Publish messages:**
   ```bash
   curl -X POST http://localhost:8080/publish \
     -H "Content-Type: application/json" \
     -d '{"topic": "notifications", "payload": "User registration complete"}'
   ```

2. **Consumer receives:**
   ```
   [consumer-1] Received message on topic 'notifications': User registration complete (ID: 1)
   ```

## Configuration

### Environment Variables

**Producer:**
- `DATABASE_URL`: PostgreSQL connection string (default: `postgres://pubsub_user:pubsub_pass@localhost:5432/pubsub_db?sslmode=disable`)

**Consumer:**
- `DATABASE_URL`: PostgreSQL connection string
- `TOPIC`: Topic to subscribe to (default: `default`)
- `CONSUMER_NAME`: Unique consumer identifier (default: auto-generated)

### Docker Compose Defaults

- PostgreSQL User: `pubsub_user`
- PostgreSQL Password: `pubsub_pass`
- Database: `pubsub_db`
- Producer Port: `8080`
- PostgreSQL Port: `5432`

## Database Schema

### messages table
Stores published messages
- `id`: Auto-incrementing primary key
- `topic`: Message topic
- `payload`: Message content
- `created_at`: Timestamp

### subscribers table
Tracks consumer progress
- `id`: Auto-incrementing primary key
- `topic`: Subscribed topic
- `subscriber_name`: Unique consumer identifier
- `last_message_id`: Last processed message ID
- `created_at`: Registration timestamp

## Monitoring

### Check Database Contents

```bash
# Connect to database
docker-compose exec postgres psql -U pubsub_user -d pubsub_db

# View messages
SELECT * FROM messages;

# View subscribers
SELECT * FROM subscribers;
```

### View Logs

```bash
# All services
docker-compose logs -f

# Specific service
docker-compose logs -f producer
docker-compose logs -f consumer
```

## How It Works

1. **Publish Phase:**
   - Producer receives HTTP request with topic and payload
   - Message is inserted into `messages` table with auto-generated ID

2. **Subscribe Phase:**
   - Consumer registers in `subscribers` table with topic and consumer name
   - Consumer stores its last processed message ID

3. **Polling Phase:**
   - Consumer queries `messages` table every 5 seconds
   - Retrieves messages where `id > last_message_id`
   - Processes each message (logs it)
   - Updates `last_message_id` in `subscribers` table

4. **State Persistence:**
   - Each consumer maintains its position via `last_message_id`
   - Multiple consumers for same topic don't interfere
   - Consumers can stop and resume without missing messages

## Limitations

- **Not a queue:**  All consumers receive all messages (broadcast model)
- **Polling-based:** Messages are delivered every 5 seconds (configurable)
- **No persistence:** Messages stored in PostgreSQL until manually purged
- **Single database:** Requires PostgreSQL, no distributed deployment

## Future Improvements

- [ ] WebSocket support for real-time delivery
- [ ] Configurable polling interval
- [ ] Message TTL (time-to-live)
- [ ] Consumer groups for load balancing
- [ ] Dead letter queue for failed messages
- [ ] Metrics collection (Prometheus)

## Troubleshooting

### Producer connection error:
```
Failed to open database: connection refused
```
**Solution:** Ensure PostgreSQL is running and accessible at the configured URL.

### Consumer not receiving messages:
- Check consumer logs: `docker-compose logs consumer`
- Verify topic name matches publisher topic
- Check database has messages: `SELECT * FROM messages;`

### Database connection issues:
- Verify PostgreSQL is healthy: `docker-compose ps`
- Check logs: `docker-compose logs postgres`

## License

MIT
