package routes

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"

	"backend/middleware"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

const (
	maxActiveSessions = 2
	sessionLifetime   = 24 * time.Hour
	userRoleID        = 2
)

// No "@" allowed, so a username can never be mistaken for an email
var (
	usernamePattern = regexp.MustCompile(`^[a-zA-Z0-9_]{3,20}$`)
	letterPattern   = regexp.MustCompile(`[A-Za-z]`)
	digitPattern    = regexp.MustCompile(`\d`)
)

type RegisterInput struct {
	Username string `json:"username" binding:"required"`
	Email    string `json:"email" binding:"required,email,max=150"`
	Password string `json:"password" binding:"required,min=8"`
}

type LoginInput struct {
	Identifier string `json:"identifier" binding:"required"`
	Password   string `json:"password" binding:"required"`
}

func RegisterAuthRoutes(router *gin.Engine, db *pgxpool.Pool) {
	auth := router.Group("/auth")
	auth.POST("/register", register(db))
	auth.POST("/login", login(db))
	auth.POST("/logout", logout(db))

	router.GET("/me", middleware.AuthMiddleware(db), func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})
}

func fail(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{"error": message})
}

func generateSessionToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func register(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		var in RegisterInput
		if err := c.ShouldBindJSON(&in); err != nil ||
			!usernamePattern.MatchString(in.Username) ||
			!letterPattern.MatchString(in.Password) ||
			!digitPattern.MatchString(in.Password) ||
			len(in.Password) > 72 { // bcrypt limit
			fail(c, http.StatusBadRequest, "Invalid registration data")
			return
		}

		hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
		if err != nil {
			fail(c, http.StatusInternalServerError, "Internal server error")
			return
		}

		email := strings.ToLower(in.Email)
		_, err = db.Exec(c.Request.Context(),
			`INSERT INTO users (name, email, password, role_id) VALUES ($1, $2, $3, $4)`,
			in.Username, email, string(hash), userRoleID)
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				fail(c, http.StatusConflict, "Email or username is already taken")
				return
			}
			fail(c, http.StatusInternalServerError, "Internal server error")
			return
		}

		c.JSON(http.StatusCreated, gin.H{"message": "Registration successful"})
	}
}

func login(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		var in LoginInput
		if err := c.ShouldBindJSON(&in); err != nil {
			fail(c, http.StatusBadRequest, "Email or username and password are required")
			return
		}
		ctx := c.Request.Context()

		var u User
		var hash string
		err := db.QueryRow(ctx, `
			SELECT id, name, email, role_id, password FROM users
			WHERE LOWER(email) = LOWER($1) OR LOWER(name) = LOWER($1)`,
			in.Identifier,
		).Scan(&u.ID, &u.Name, &u.Email, &u.RoleID, &hash)
		if errors.Is(err, pgx.ErrNoRows) {
			fail(c, http.StatusUnauthorized, "Invalid credentials")
			return
		}
		if err != nil {
			fail(c, http.StatusInternalServerError, "Internal server error")
			return
		}
		if bcrypt.CompareHashAndPassword([]byte(hash), []byte(in.Password)) != nil {
			fail(c, http.StatusUnauthorized, "Invalid credentials")
			return
		}

		token, err := generateSessionToken()
		if err != nil {
			fail(c, http.StatusInternalServerError, "Internal server error")
			return
		}
		expiresAt := time.Now().Add(sessionLifetime)

		// BeginFunc commits on success and rolls back on error
		err = pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
			// Lock the user row so simultaneous logins run one at a time
			if _, err := tx.Exec(ctx, `SELECT id FROM users WHERE id = $1 FOR UPDATE`, u.ID); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx,
				`DELETE FROM sessions WHERE user_id = $1 AND expires_at <= NOW()`, u.ID); err != nil {
				return err
			}
			// clock_timestamp() gives the real insert time, not the transaction start
			if _, err := tx.Exec(ctx, `
				INSERT INTO sessions (user_id, token, device_info, expires_at, created_at)
				VALUES ($1, $2, LEFT($3, 255), $4, clock_timestamp())`,
				u.ID, middleware.HashToken(token), c.Request.UserAgent(), expiresAt); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `
				DELETE FROM sessions WHERE id IN (
					SELECT id FROM sessions WHERE user_id = $1
					ORDER BY created_at DESC, id DESC OFFSET $2
				)`, u.ID, maxActiveSessions)
			return err
		})
		if err != nil {
			fail(c, http.StatusInternalServerError, "Failed to create session")
			return
		}

		c.JSON(http.StatusOK, gin.H{"data": gin.H{
			"message":    "Login successful",
			"token":      token,
			"expires_at": expiresAt,
			"user":       u,
		}})
	}
}

func logout(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := middleware.ExtractBearerToken(c)
		if token == "" {
			fail(c, http.StatusUnauthorized, "Missing token")
			return
		}
		if _, err := db.Exec(c.Request.Context(),
			`DELETE FROM sessions WHERE token = $1`, middleware.HashToken(token)); err != nil {
			fail(c, http.StatusInternalServerError, "Failed to logout")
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Logged out successfully"})
	}
}
