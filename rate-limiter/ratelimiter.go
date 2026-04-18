package main

import (
    "fmt"
    "net/http"
    "time"

    "github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
)

const (
    LIMIT  = 5  // max 5 requests
    WINDOW = 60 // per 60 seconds
)

func RateLimitMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        // Use IP address as the unique key per user
        ip := c.ClientIP()
        key := fmt.Sprintf("rate:%s", ip)

        now := time.Now().UnixMilli() // current time in milliseconds
        windowStart := now - (WINDOW * 1000) // 60 seconds ago

        // Redis pipeline = multiple commands sent at once (faster)
        pipe := rdb.Pipeline()

        // Remove timestamps older than our window
        pipe.ZRemRangeByScore(ctx, key, "0", fmt.Sprintf("%d", windowStart))

        // Count remaining timestamps (= requests in last 60s)
        countCmd := pipe.ZCard(ctx, key)

        // Add current timestamp
        pipe.ZAdd(ctx, key, &redis.Z{
            Score:  float64(now),
            Member: now,
        })

        // Set expiry so Redis auto-cleans old keys
        pipe.Expire(ctx, key, time.Duration(WINDOW)*time.Second)

        pipe.Exec(ctx)

        count := countCmd.Val()

        if count >= LIMIT {
            c.JSON(http.StatusTooManyRequests, gin.H{
                "error": "Rate limit exceeded. Try again later.",
            })
            c.Abort() // stop the request here, don't proceed
            return
        }

        c.Next() // allow the request to continue
    }
}