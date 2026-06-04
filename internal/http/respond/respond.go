package respond

import "github.com/gin-gonic/gin"

func JSON(c *gin.Context, status int, value any) {
	c.JSON(status, value)
}

func Error(c *gin.Context, status int, code string, message string) {
	c.JSON(status, gin.H{
		"error": gin.H{
			"code":    code,
			"message": message,
		},
	})
}
