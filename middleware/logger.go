package middleware

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
)

// Logger is a custom Gin middleware that logs the HTTP method, path, and
// request latency for every incoming request.
//
//	[BuildGram] POST /api/v1/users | 204.75µs
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// Hand off to the next handler in the chain.
		c.Next()

		latency := time.Since(start)
		fmt.Printf("[BuildGram] %s %s | %v\n", c.Request.Method, c.Request.URL.Path, latency)
	}
}
