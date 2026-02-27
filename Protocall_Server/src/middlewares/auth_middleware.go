package middlewares

import (
	"crimsomlabs.com/protocall_server/src/services"
	"github.com/gin-gonic/gin"
)

func AuthMiddleware() func(c *gin.Context) {

	return func(c *gin.Context) {
		// Implement your authentication logic here
		// For example, you can check for a valid token in the request header
		token := c.GetHeader("Authorization")
		if token == "" {
			c.JSON(401, gin.H{"error": "Unauthorized"})
			c.Abort()
			return
		}

		token = token[len("Bearer "):]

		//actual token
		claims, err := services.JwtServiceInstance.ValidateToken(token)
		if err != nil {
			c.JSON(401, gin.H{"error": "Unauthorized"})
			c.Abort()
			return
		}

		// You can set user information in the context if needed
		c.Set("user_id", claims["user_id"])
		c.Set("username", claims["username"])
	}
}
