package middleware

import (
	"net/http"
	"strings"

	"payment-order-api/internal/auth"
	"payment-order-api/internal/model"

	"github.com/gin-gonic/gin"
)

const UserIDKey = "user_id"

func JWT(authSvc *auth.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		token := strings.TrimPrefix(header, "Bearer ")
		if token == "" || token == header {
			c.AbortWithStatusJSON(http.StatusUnauthorized, model.ErrorResponse{Error: "missing bearer token"})
			return
		}
		userID, err := authSvc.ValidateToken(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, model.ErrorResponse{Error: "invalid bearer token"})
			return
		}
		c.Set(UserIDKey, userID)
		c.Next()
	}
}

func UserID(c *gin.Context) int64 {
	value, ok := c.Get(UserIDKey)
	if !ok {
		return 0
	}
	userID, _ := value.(int64)
	return userID
}
