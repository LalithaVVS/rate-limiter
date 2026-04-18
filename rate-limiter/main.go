package main

import (
    "context"
    "net/http"

    "github.com/gin-gonic/gin"
    "github.com/go-redis/redis/v8"
)

var ctx = context.Background()
var rdb *redis.Client

func newRedisClient() *redis.Client {
    return redis.NewClient(&redis.Options{
        Addr: "localhost:6379",
    })
}

func main() {
    // Connect to Redis
    rdb = newRedisClient()

    // Create web server
    r := gin.Default()

    // One route, protected by our rate limiter
    r.GET("/api", RateLimitMiddleware(), func(c *gin.Context) {
        c.JSON(http.StatusOK, gin.H{
            "message": "Request successful!",
        })
    })

    r.Run(":8080") // Start server on port 8080
}