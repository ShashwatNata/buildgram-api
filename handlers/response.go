package handlers

import "github.com/gin-gonic/gin"

// successResponse sends a standardised success envelope.
func successResponse(c *gin.Context, code int, data any) {
	c.JSON(code, gin.H{
		"status": "success",
		"data":   data,
	})
}

// errorResponse sends a standardised error envelope.
func errorResponse(c *gin.Context, code int, message string) {
	c.JSON(code, gin.H{
		"status":  "error",
		"message": message,
	})
}
