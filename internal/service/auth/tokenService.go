package auth

import (
	"feed/config"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)


type authConfig struct {
	SecretKey string
	Expireation string
}

func ExportAuthConfig() authConfig {
	return authConfig{
		SecretKey: config.GetString("AUTH_SECRET_KEY", "0Q9RiwMKjyk34l0w19WrYrvVKl4qTM7l7mFGKAzAfirALzJlsu0AxQigisB8yW5a"),
		Expireation: config.GetString("AUTH_EXPIRATION", "30d"),
	}
}	

func parseExpiration(value string) time.Duration {
	if d, err := time.ParseDuration(value); err == nil {
		return d
	}
	if strings.HasSuffix(value, "d") {
		days, err := strconv.Atoi(strings.TrimSuffix(value, "d"))
		if err == nil {
			return time.Duration(days) * 24 * time.Hour
		}
	}
	return 30 * 24 * time.Hour
}

func GenerateToken(userID uint64) string {
	claims := jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(parseExpiration(ExportAuthConfig().Expireation)).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString([]byte(ExportAuthConfig().SecretKey))
	if err != nil {
		log.Printf("Error signing token: %v", err)
		return ""
	}
	return signedToken
}

func AuthMiddleware() func(*gin.Context) {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		tokeenStr := strings.TrimPrefix(header, "Bearer ")
		if tokeenStr == "" {
					c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
			return
		}
		token, err := jwt.Parse(tokeenStr, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(ExportAuthConfig().SecretKey), nil
		})
		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			return
		}
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok || claims["user_id"] == nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token claims"})
			return
		}
		userIDFloat, ok := claims["user_id"].(float64)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid user ID in token"})
			return
		}
		userID := uint64(userIDFloat)
		c.Set("user_id", userID)
		c.Next()
	}
}