package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware(token string) gin.HandlerFunc {
	return func(ctx *gin.Context) {

		// get Authorization header
		authHeader := ctx.GetHeader("Authorization")

		// check if header is empty
		if authHeader == "" {
			ctx.AbortWithStatusJSON(401, gin.H{
				"status":  "error",
				"message": "Unauthorized: Missing Authorization header",
				"data":    nil,
			})
			return
		}

		// Expect format: "Bearer <token>"
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			ctx.AbortWithStatusJSON(401, gin.H{
				"status":  "error",
				"message": "Unauthorized: Invalid Authorization header format, ex: \"Bearer <token>\"",
				"data":    nil,
			})
			return
		}

		// Validate token
		if parts[1] != token {
			ctx.AbortWithStatusJSON(401, gin.H{
				"status":  "error",
				"message": "Unauthorized: Invalid token",
				"data":    nil,
			})
			return
		}

		// Token is valid → continue
		ctx.Next()
	}
}
