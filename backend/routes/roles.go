package routes

import (
	"errors"
	"net/http"

	"backend/middleware"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CreateRoleInput struct {
	Name string `json:"name" binding:"required"`
}

type Role struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func RegisterRoleRoutes(router *gin.Engine, db *pgxpool.Pool) {
	roles := router.Group("/roles")
	roles.Use(middleware.AuthMiddleware(db), middleware.AdminOnly(db))
	{
		roles.GET("", getRoles(db))          // GET    /roles
		roles.GET("/:id", getRoleByID(db))   // GET    /roles/:id
		roles.POST("", createRole(db))       // POST   /roles
		roles.PUT("/:id", updateRole(db))    // PUT    /roles/:id
		roles.DELETE("/:id", deleteRole(db)) // DELETE /roles/:id
	}
}

func getRoles(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		query := `SELECT id, name FROM roles ORDER BY id ASC`

		rows, err := db.Query(c.Request.Context(), query)
		if err != nil {
			c.IndentedJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		roles := []Role{}
		for rows.Next() {
			var r Role
			if err := rows.Scan(&r.ID, &r.Name); err != nil {
				c.IndentedJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			roles = append(roles, r)
		}

		if err := rows.Err(); err != nil {
			c.IndentedJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.IndentedJSON(http.StatusOK, gin.H{"data": roles})
	}
}

func getRoleByID(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		query := `SELECT id, name FROM roles WHERE id = $1`

		var r Role
		err := db.QueryRow(c.Request.Context(), query, id).Scan(&r.ID, &r.Name)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				c.IndentedJSON(http.StatusNotFound, gin.H{"error": "Role not found"})
				return
			}
			c.IndentedJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.IndentedJSON(http.StatusOK, gin.H{"data": r})
	}
}

func createRole(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input CreateRoleInput
		if err := c.ShouldBindJSON(&input); err != nil {
			c.IndentedJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		var newID int
		query := `INSERT INTO roles (name) VALUES ($1) RETURNING id`
		err := db.QueryRow(c.Request.Context(), query, input.Name).Scan(&newID)
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				c.IndentedJSON(http.StatusConflict, gin.H{"error": "Role already exists"})
				return
			}
			c.IndentedJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.IndentedJSON(http.StatusCreated, gin.H{
			"message": "Role created",
			"data":    Role{ID: newID, Name: input.Name},
		})
	}
}

func updateRole(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		var input CreateRoleInput
		if err := c.ShouldBindJSON(&input); err != nil {
			c.IndentedJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		var r Role
		query := `UPDATE roles SET name = $1 WHERE id = $2 RETURNING id, name`
		err := db.QueryRow(c.Request.Context(), query, input.Name, id).Scan(&r.ID, &r.Name)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				c.IndentedJSON(http.StatusNotFound, gin.H{"error": "Role not found"})
				return
			}
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				c.IndentedJSON(http.StatusConflict, gin.H{"error": "Role name already exists"})
				return
			}
			c.IndentedJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.IndentedJSON(http.StatusOK, gin.H{
			"message": "Role updated",
			"data":    r,
		})
	}
}

func deleteRole(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		query := `DELETE FROM roles WHERE id = $1`

		cmdTag, err := db.Exec(c.Request.Context(), query, id)
		if err != nil {
			c.IndentedJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		if cmdTag.RowsAffected() == 0 {
			c.IndentedJSON(http.StatusNotFound, gin.H{"error": "Role not found"})
			return
		}

		c.IndentedJSON(http.StatusOK, gin.H{"message": "Role deleted"})
	}
}