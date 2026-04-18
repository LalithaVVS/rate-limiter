package main

import (
    "net/http"
    "net/http/httptest"
    "testing"

    "github.com/gin-gonic/gin"
)

func setupRouter() *gin.Engine {
    rdb = newRedisClient()
    r := gin.Default()
    r.GET("/api", RateLimitMiddleware(), func(c *gin.Context) {
        c.JSON(http.StatusOK, gin.H{"message": "ok"})
    })
    return r
}

func TestRateLimiter_AllowsUnderLimit(t *testing.T) {
    r := setupRouter()
    for i := 0; i < 5; i++ {
        req, _ := http.NewRequest("GET", "/api", nil)
        req.Header.Set("X-Forwarded-For", "1.2.3.4")
        w := httptest.NewRecorder()
        r.ServeHTTP(w, req)
        if w.Code != http.StatusOK {
            t.Errorf("Request %d: expected 200, got %d", i+1, w.Code)
        }
    }
}

func TestRateLimiter_BlocksOverLimit(t *testing.T) {
    r := setupRouter()
    for i := 0; i < 6; i++ {
        req, _ := http.NewRequest("GET", "/api", nil)
        req.Header.Set("X-Forwarded-For", "5.6.7.8")
        w := httptest.NewRecorder()
        r.ServeHTTP(w, req)
        if i == 5 && w.Code != http.StatusTooManyRequests {
            t.Errorf("Expected 429 on 6th request, got %d", w.Code)
        }
    }
}