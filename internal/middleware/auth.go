package middleware

import (
	"football-team-manager/internal/lib"
	"football-team-manager/internal/services"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware(s services.UserService) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.Request.Header["Authorization"]

		if header == nil {
			c.Abort()
			c.Writer.WriteHeader(http.StatusUnauthorized)
			_, err := c.Writer.Write([]byte("unauthorized"))
			if err != nil {
				return
			}
			return
		}

		split := strings.Split(header[0], " ")
		if len(split) != 2 || strings.ToLower(split[0]) != "bearer" {
			c.Abort()
			c.Writer.WriteHeader(http.StatusUnauthorized)
			_, err := c.Writer.Write([]byte("bearer token format needed"))
			if err != nil {
				return
			}
			return
		}

		email, err := lib.VerifyToken(split[1])
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "unauthorized"})
			return
		}

		user, err := s.FindByEmail(c, email)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "unauthorized"})
			return
		}

		c.Set("user_id", user.ID.String())
		c.Set("user_role", user.Role)

		c.Next()
	}
}
