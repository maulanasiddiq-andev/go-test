package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

const adminRoleID = 1

// AdminOnly must run after AuthMiddleware
func AdminOnly(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		var isAdmin bool
		err := db.QueryRow(c.Request.Context(),
			`SELECT EXISTS (SELECT 1 FROM users WHERE id = $1 AND role_id = $2)`,
			c.GetInt("user_id"), adminRoleID,
		).Scan(&isAdmin)

		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
			return
		}
		if !isAdmin {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Admin access required"})
			return
		}
		c.Next()
	}
}
