# Distributed Rate Limiter

A sliding window rate limiter built in Go + Redis.

## How it works
- Tracks requests per IP using Redis Sorted Sets
- Allows 5 requests per 60-second window
- Works across multiple server instances (distributed)

## Tech Stack
- Go 1.22
- Redis 7
- Gin (HTTP framework)

## Performance
- Handles X req/s (run your benchmark here)
- p99 latency: Xms

## Run locally
docker run -d -p 6379:6379 redis
go run .
