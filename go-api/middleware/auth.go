package middleware

import (
	"blog-api/models"
	"errors"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"
)

func AuthRequired(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		parts := strings.Fields(c.GetHeader("Authorization"))
		if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Bearer Token Diperlukan!",
			})
		}

		claims := &jwt.RegisteredClaims{}
		token, err := jwt.ParseWithClaims(parts[1], claims, func(token *jwt.Token) (interface{}, error) {
			return []byte(os.Getenv("JWT_SECRET")), nil
		}, jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())

		if err != nil || !token.Valid || claims.ID == "" {
			c.AbortWithStatusJSON(401, gin.H{
				"error": "Token Tidak Valid atau Kadaluwarsa!",
			})
			return
		}

		id, err := strconv.ParseUint(claims.Subject, 10, strconv.IntSize)
		if err != nil || id == 0 {
			c.AbortWithStatusJSON(401, gin.H{
				"error": "Token Tidak Valid!",
			})
			return
		}

		var session models.Session

		err = db.Where("id = ? AND user_id = ? AND expires_at > ?", claims.ID, uint(id), time.Now().UTC()).First(&session).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.AbortWithStatusJSON(401, gin.H{
				"error": "Sesi Tidak Aktif!",
			})
			return
		}

		if err != nil {
			c.AbortWithStatusJSON(500, gin.H{
				"error": "Gagal Memeriksa Sesi!",
			})
		}

		c.Set("user_id", uint(id))
		c.Set("session_id", session.ID)
		c.Next()

	}
}
