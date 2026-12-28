package routes

import (
	"errors"
	"net/http"

	"backend/middleware"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

// CreateUserInput defines what the client must send in the JSON body
type CreateUserInput struct {
	Name   string `json:"name" binding:"required"`
	Email  string `json:"email" binding:"required,email"`
	// RoleID int    `json:"role_id" binding:"required"`
	Password  string `json:"password" binding:"required"` // optional, no "required" tag
}

type UpdateUserInput struct {
	Name  string `json:"name" binding:"required"`
	Email string `json:"email" binding:"required,email"`
}

type User struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Email  string `json:"email"`
	RoleID *int `json:"role_id,omitempty"`
	Password  string `json:"password,omitempty"`
}

func RegisterUserRoutes(router *gin.Engine, db *pgxpool.Pool) {
	auth := middleware.AuthMiddleware(db)
	admin := middleware.AdminOnly(db)

	users := router.Group("/users")
	users.Use(auth) // all /users routes require auth
	{
		users.GET("", admin, getUsers(db))
		users.GET("/:id", getUserByID(db))

		// Admin-only routes
		users.POST("", admin, createUser(db))
		users.PUT("/:id", admin, updateUser(db))
		users.DELETE("/:id", admin, deleteUser(db))
	}
}

func getUsers(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		query := `SELECT id, name, email FROM users ORDER BY id ASC`

		rows, err := db.Query(c.Request.Context(), query)
		if err != nil {
			c.IndentedJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		// Initialize as an empty slice so JSON returns [] instead of null if no users exist
		users := []User{}
		for rows.Next() {
			var u User
			if err := rows.Scan(&u.ID, &u.Name, &u.Email); err != nil {
				c.IndentedJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			users = append(users, u)
		}

		if err := rows.Err(); err != nil {
			c.IndentedJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.IndentedJSON(http.StatusOK, gin.H{"data": users})
	}
}

// Get a single user by ID
func getUserByID(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		query := `SELECT id, name, email FROM users WHERE id = $1`

		var u User
		err := db.QueryRow(c.Request.Context(), query, id).Scan(&u.ID, &u.Name, &u.Email)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				c.IndentedJSON(http.StatusNotFound, gin.H{"error": "User not found"})
				return
			}
			c.IndentedJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.IndentedJSON(http.StatusOK, gin.H{"data": u})
	}
}

func createUser(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input CreateUserInput
		if err := c.ShouldBindJSON(&input); err != nil {
			c.IndentedJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Hash the plain-text password
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
		if err != nil {
			c.IndentedJSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
			return
		}

		var newID int
		query := `
			INSERT INTO users (name, email, password)
			VALUES ($1, $2, $3)
			RETURNING id
		`

		err = db.QueryRow(
			c.Request.Context(),
			query,
			input.Name,
			input.Email,
			string(hashedPassword), // <-- save the hash, not input.Password
		).Scan(&newID)

		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				c.IndentedJSON(http.StatusConflict, gin.H{"error": "Email already exists"})
				return
			}
			c.IndentedJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		newUser := User{
			ID:    newID,
			Name:  input.Name,
			Email: input.Email,
		}

		c.IndentedJSON(http.StatusCreated, gin.H{
			"message": "User created",
			"data":    newUser,
		})
	}
}

func updateUser(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		var input UpdateUserInput
		if err := c.ShouldBindJSON(&input); err != nil {
			c.IndentedJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		var u User
		query := `
			UPDATE users
			SET name = $1, email = $2
			WHERE id = $3
			RETURNING id, name, email
		`
		err := db.QueryRow(c.Request.Context(), query, input.Name, input.Email, id).Scan(&u.ID, &u.Name, &u.Email)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				c.IndentedJSON(http.StatusNotFound, gin.H{"error": "User not found"})
				return
			}
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				c.IndentedJSON(http.StatusConflict, gin.H{"error": "Email already exists"})
				return
			}
			c.IndentedJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.IndentedJSON(http.StatusOK, gin.H{
			"message": "User updated",
			"data":    u,
		})
	}
}

func deleteUser(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		query := `DELETE FROM users WHERE id = $1`

		cmdTag, err := db.Exec(c.Request.Context(), query, id)
		if err != nil {
			c.IndentedJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		if cmdTag.RowsAffected() == 0 {
			c.IndentedJSON(http.StatusNotFound, gin.H{"error": "User not found"})
			return
		}

		c.IndentedJSON(http.StatusOK, gin.H{"message": "User deleted"})
	}
}