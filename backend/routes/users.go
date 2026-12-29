package routes

import (
	"net/http"
	"strconv"

	"backend/middleware"
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type User struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Email  string `json:"email"`
	RoleID int    `json:"role_id"`
}

func RegisterUserRoutes(router *gin.Engine, db *pgxpool.Pool) {
	users := router.Group("/users")
	users.Use(middleware.AuthMiddleware(db), middleware.AdminOnly(db))
	users.GET("", getUsers(db))
	users.DELETE("/:id/sessions", forceLogout(db))
	users.GET("/:id/profile", getUserProfile(db))
}

func getUsers(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		rows, err := db.Query(c.Request.Context(),
			`SELECT id, name, email, role_id FROM users ORDER BY id`)
		if err != nil {
			fail(c, http.StatusInternalServerError, "Failed to load users")
			return
		}
		users, err := pgx.CollectRows(rows, pgx.RowToStructByPos[User])
		if err != nil {
			fail(c, http.StatusInternalServerError, "Failed to load users")
			return
		}
		c.JSON(http.StatusOK, gin.H{"data": users})
	}
}

// forceLogout ends every session of another user
func forceLogout(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id == c.GetInt("user_id") {
			fail(c, http.StatusBadRequest, "Invalid user ID")
			return
		}
		if _, err := db.Exec(c.Request.Context(),
			`DELETE FROM sessions WHERE user_id = $1`, id); err != nil {
			fail(c, http.StatusInternalServerError, "Failed to force logout")
			return
		}
		c.Status(http.StatusNoContent)
	}
}

func getUserProfile(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			fail(c, http.StatusBadRequest, "Invalid user ID")
			return
		}

		var p Profile
		err = db.QueryRow(c.Request.Context(),
			`SELECT `+profileColumns+` FROM users WHERE id = $1`, id,
		).Scan(&p.Name, &p.Email, &p.Address, &p.WaNumber, &p.BirthDate)
		if errors.Is(err, pgx.ErrNoRows) {
			fail(c, http.StatusNotFound, "User not found")
			return
		}
		if err != nil {
			fail(c, http.StatusInternalServerError, "Failed to load profile")
			return
		}
		c.JSON(http.StatusOK, gin.H{"data": p})
	}
}
