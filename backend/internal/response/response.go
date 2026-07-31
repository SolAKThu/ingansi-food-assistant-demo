package response

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

func OK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, gin.H{"request_id": RequestID(c), "data": data})
}
func Created(c *gin.Context, data any) {
	c.JSON(http.StatusCreated, gin.H{"request_id": RequestID(c), "data": data})
}
func Error(c *gin.Context, status int, code, message string) {
	c.JSON(status, gin.H{"request_id": RequestID(c), "error": gin.H{"code": code, "message": message}})
}
func ErrorDetails(c *gin.Context, status int, code, message string, details any) {
	c.JSON(status, gin.H{"request_id": RequestID(c), "error": gin.H{"code": code, "message": message, "details": details}})
}
func RequestID(c *gin.Context) string {
	v, _ := c.Get("request_id")
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}
