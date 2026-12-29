package routes

import (
	"net/http"
	"strconv"
	"time"

	"backend/middleware"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// SessionInfo deliberately leaves out the token
type SessionInfo struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Device    string    `json:"device_info"`
	CreatedAt time.Time `json:"created_at"`
}

func RegisterSessionRoutes(router *gin.Engine, db *pgxpool.Pool) {
	sessions := router.Group("/sessions")
	sessions.Use(middleware.AuthMiddleware(db), middleware.AdminOnly(db))
	{
		sessions.GET("", getSessions(db))
		sessions.DELETE("/:id", terminateSession(db))
	}
}

func getSessions(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		rows, err := db.Query(c.Request.Context(), `
			SELECT s.id, u.name, u.email, COALESCE(s.device_info, ''), s.created_at
			FROM sessions s
			JOIN users u ON u.id = s.user_id
			WHERE s.expires_at > NOW() AND s.user_id <> $1
			ORDER BY s.created_at DESC`, c.GetInt("user_id"))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load sessions"})
			return
		}

		sessions, err := pgx.CollectRows(rows, pgx.RowToStructByPos[SessionInfo])
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load sessions"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"data": sessions})
	}
}

func terminateSession(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid session ID"})
			return
		}

		tag, err := db.Exec(c.Request.Context(),
			`DELETE FROM sessions WHERE id = $1 AND user_id <> $2`, id, c.GetInt("user_id"))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to terminate session"})
			return
		}
		if tag.RowsAffected() == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "Session not found"})
			return
		}
		c.Status(http.StatusNoContent)
	}
}
