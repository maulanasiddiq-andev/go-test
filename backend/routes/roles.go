package routes

import (
	"net/http"

	"backend/middleware"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Role struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func RegisterRoleRoutes(router *gin.Engine, db *pgxpool.Pool) {
	roles := router.Group("/roles")
	roles.Use(middleware.AuthMiddleware(db), middleware.AdminOnly(db))
	roles.GET("", getRoles(db))
}

func getRoles(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		rows, err := db.Query(c.Request.Context(), `SELECT id, name FROM roles ORDER BY id`)
		if err != nil {
			fail(c, http.StatusInternalServerError, "Failed to load roles")
			return
		}
		roles, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Role])
		if err != nil {
			fail(c, http.StatusInternalServerError, "Failed to load roles")
			return
		}
		c.JSON(http.StatusOK, gin.H{"data": roles})
	}
}
