package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

type rlClient struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

var (
	rlMu      sync.Mutex
	rlClients = make(map[string]*rlClient)
)

// cleanup interval + client TTL to avoid memory growth
const (
	rlCleanupInterval = 5 * time.Minute
	rlClientTTL       = 15 * time.Minute
)

func init() {
	go func() {
		ticker := time.NewTicker(rlCleanupInterval)
		defer ticker.Stop()

		for range ticker.C {
			rlMu.Lock()
			cutoff := time.Now().Add(-rlClientTTL)
			for ip, c := range rlClients {
				if c.lastSeen.Before(cutoff) {
					delete(rlClients, ip)
				}
			}
			rlMu.Unlock()
		}
	}()
}

func getIPLimiter(ip string) *rate.Limiter {
	rlMu.Lock()
	defer rlMu.Unlock()

	if c, ok := rlClients[ip]; ok {
		c.lastSeen = time.Now()
		return c.limiter
	}

	// 5 req/sec with burst of 10
	lim := rate.NewLimiter(rate.Limit(5), 10)
	rlClients[ip] = &rlClient{limiter: lim, lastSeen: time.Now()}
	return lim
}

func RateLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		lim := getIPLimiter(ip)

		if !lim.Allow() {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "rate limit exceeded",
			})
			return
		}

		c.Next()
	}
}
