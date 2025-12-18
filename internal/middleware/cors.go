package middleware

import (
	"os"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func CORS() gin.HandlerFunc {
	// You can set CORS_ORIGINS in env, e.g.:
	// CORS_ORIGINS=http://localhost:4200,http://localhost:3000
	raw := os.Getenv("CORS_ORIGINS")

	var origins []string
	if raw == "" {
		// safe defaults for local dev
		origins = []string{"http://localhost:4200", "http://localhost:3000"}
	} else {
		parts := strings.Split(raw, ",")
		for _, p := range parts {
			p = strings.TrimSpace(p)
			if p != "" {
				origins = append(origins, p)
			}
		}
	}

	return cors.New(cors.Config{
		AllowOrigins:     origins,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Authorization", "Content-Type"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	})
}
