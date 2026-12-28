package routes

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"time"

	"backend/middleware"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type RegisterInput struct {
	Username string `json:"username" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type LoginInput struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

const maxActiveSessions = 2

func generateSessionToken() (string, error) {
	b := make([]byte, 32) // 32 bytes = 64 hex chars
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func RegisterAuthRoutes(router *gin.Engine, db *pgxpool.Pool) {
	auth := router.Group("/auth")
	{
		auth.POST("/register", register(db))
		auth.POST("/login", login(db))
		auth.POST("/logout", logout(db))
	}

	router.GET("/me", middleware.AuthMiddleware(db), func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})
}

func register(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input RegisterInput
		if err := c.ShouldBindJSON(&input); err != nil {
			c.IndentedJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
		if err != nil {
			c.IndentedJSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
			return
		}

		var newID int
		query := `
			INSERT INTO users (name, email, password, role_id)
			VALUES ($1, $2, $3, $4)
			RETURNING id
		`
		err = db.QueryRow(
			c.Request.Context(),
			query,
			input.Username,
			input.Email,
			string(hashedPassword),
			2, // Default role_id for new users is 2 (user)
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

		c.IndentedJSON(http.StatusCreated, gin.H{
			"message": "Registration successful",
			"data": User{
				ID:    newID,
				Name:  input.Username,
				Email: input.Email,
			},
		})
	}
}

func login(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input LoginInput
		if err := c.ShouldBindJSON(&input); err != nil {
			c.IndentedJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		ctx := c.Request.Context()

		var u User
		var storedHash string
		query := `SELECT id, name, email, password, role_id FROM users WHERE email = $1`
		err := db.QueryRow(ctx, query, input.Email).Scan(&u.ID, &u.Name, &u.Email, &storedHash, &u.RoleID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				c.IndentedJSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
				return
			}
			c.IndentedJSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
			return
		}

		if err := bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(input.Password)); err != nil {
			c.IndentedJSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
			return
		}

		token, err := generateSessionToken()
		if err != nil {
			c.IndentedJSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate session"})
			return
		}

		tx, err := db.Begin(ctx)
		if err != nil {
			c.IndentedJSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
			return
		}
		defer tx.Rollback(ctx)

		// 1. Clean up already-expired sessions for this user first
		_, err = tx.Exec(ctx, `DELETE FROM sessions WHERE user_id = $1 AND expires_at <= NOW()`, u.ID)
		if err != nil {
			c.IndentedJSON(http.StatusInternalServerError, gin.H{"error": "Failed to clean sessions"})
			return
		}

		// 2. Insert the new session
		expiresAt := time.Now().Add(24 * time.Hour)
		deviceInfo := c.Request.UserAgent()
		_, err = tx.Exec(ctx, `
			INSERT INTO sessions (user_id, token, device_info, expires_at)
			VALUES ($1, $2, $3, $4)
		`, u.ID, token, deviceInfo, expiresAt)
		if err != nil {
			c.IndentedJSON(http.StatusInternalServerError, gin.H{"error": "Failed to create session"})
			return
		}

		// 3. Delete any sessions beyond the newest 2 (oldest get terminated)
		_, err = tx.Exec(ctx, `
			DELETE FROM sessions
			WHERE id IN (
				SELECT id FROM sessions
				WHERE user_id = $1
				ORDER BY created_at DESC, id DESC
				OFFSET $2
			)
		`, u.ID, maxActiveSessions)
		if err != nil {
			c.IndentedJSON(http.StatusInternalServerError, gin.H{"error": "Failed to enforce session limit"})
			return
		}

		if err := tx.Commit(ctx); err != nil {
			c.IndentedJSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
			return
		}
		c.IndentedJSON(http.StatusOK, gin.H{
			"data": gin.H{
				"message":    "Login successful",
				"token":      token,
				"expires_at": expiresAt,
				"user":       u,
			},
		})
	}
}

func logout(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := middleware.ExtractBearerToken(c)
		if token == "" {
			c.IndentedJSON(http.StatusUnauthorized, gin.H{"error": "Missing token"})
			return
		}

		_, err := db.Exec(c.Request.Context(), `DELETE FROM sessions WHERE token = $1`, token)
		if err != nil {
			c.IndentedJSON(http.StatusInternalServerError, gin.H{"error": "Failed to logout"})
			return
		}

		c.IndentedJSON(http.StatusOK, gin.H{"message": "Logged out successfully"})
	}
}