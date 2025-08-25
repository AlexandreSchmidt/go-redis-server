# Go Redis Server

A simple Redis-compatible server implementation written in Go. Features basic Redis commands (SET, GET, HSET, HGET) with AOF (Append-Only File) persistence for data durability.

## Features

- Redis-compatible protocol (RESP)
- Basic commands: SET, GET, HSET, HGET
- AOF persistence for data recovery
- Environment-aware configuration (DEV/PRD)

## Running Locally

```bash
# Start the server
go run .

# Server will be available at localhost:6379
# Data is stored in database.aof
```

## Running with Docker

```bash
# Build the image
docker build -t redis-server .

# Run with persistent volume
docker run -v redis-data:/app/data -p 6379:6379 redis-server

# Or run with bind mount to local directory
docker run -v $(pwd)/data:/app/data -p 6379:6379 redis-server
```

## Testing

Connect using any Redis client:

```bash
# Using redis-cli
redis-cli -p 6379

# Example commands
SET name "Alexandre"
GET name
HSET user:1 name "Alexandre" age "30"
HGET user:1 name
```

## Environment

- **Local Development**: Data stored in `./database.aof`
- **Production (Docker)**: Data stored in `/app/data/database.aof` (volume mounted)
