# High-Performance Rate Limiter

A production-ready, high-performance rate limiter built with Go, featuring multiple algorithms and Redis support.

## Features

- ✅ Token Bucket Algorithm
- ✅ Leaky Bucket Algorithm
- ✅ Thread-safe implementation
- ✅ REST API with Gin
- ✅ Docker & Docker Compose
- ✅ Configurable rate limits

## Quick Start

### Run Locally

1. Install dependencies:

```bash
go mod tidy
```

2. Run the server:

```bash
go run cmd/server/main.go
```

3. Test the API:

```bash
curl http://localhost:8080/ping
```

### Run with Docker

```bash
docker-compose up --build
```

## API Endpoints

- `GET /ping` - Test endpoint
- `GET /health` - Health check
- `GET /status` - Check available tokens

## Testing Rate Limiting

```bash
# Send multiple requests quickly
for i in {1..15}; do curl http://localhost:8080/ping; echo ""; done
```

You should see some requests succeed and others get rate limited (429 status).

## Configuration

Edit `pkg/config/config.go` to modify:

- Rate limits (capacity, refill rate)
- Server port
- Redis connection

## Development Roadmap

- [x] Phase 1: Core rate limiting algorithms
- [ ] Phase 2: Redis integration
- [ ] Phase 3: Advanced features
- [ ] Phase 4: Production deployment

## License

MIT
