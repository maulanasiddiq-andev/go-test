package routes

import (
	"errors"
	"net/http"
	"regexp"

	"backend/middleware"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Profile struct {
	Name      string `json:"name" binding:"required,max=100"`
	Email     string `json:"email"` // read-only
	Address   string `json:"address" binding:"max=500"`
	WaNumber  string `json:"wa_number"`
	BirthDate string `json:"birth_date" binding:"omitempty,datetime=2006-01-02"`
}

var waPattern = regexp.MustCompile(`^(\+?\d{8,15})?$`)

const profileColumns = `name, email, address, wa_number, COALESCE(to_char(birth_date, 'YYYY-MM-DD'), '')`

func RegisterProfileRoutes(router *gin.Engine, db *pgxpool.Pool) {
	profile := router.Group("/profile")
	profile.Use(middleware.AuthMiddleware(db))
	{
		profile.GET("", getProfile(db))
		profile.PUT("", updateProfile(db))
	}
}

func getProfile(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		var p Profile
		err := db.QueryRow(c.Request.Context(),
			`SELECT `+profileColumns+` FROM users WHERE id = $1`, c.GetInt("user_id"),
		).Scan(&p.Name, &p.Email, &p.Address, &p.WaNumber, &p.BirthDate)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load profile"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"data": p})
	}
}

func updateProfile(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		var p Profile
		if err := c.ShouldBindJSON(&p); err != nil || !waPattern.MatchString(p.WaNumber) || !usernamePattern.MatchString(p.Name) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid profile data"})
			return
		}

		err := db.QueryRow(c.Request.Context(), `
			UPDATE users
			SET name = $1, address = $2, wa_number = $3, birth_date = NULLIF($4::text, '')::date
			WHERE id = $5
			RETURNING `+profileColumns,
			p.Name, p.Address, p.WaNumber, p.BirthDate, c.GetInt("user_id"),
		).Scan(&p.Name, &p.Email, &p.Address, &p.WaNumber, &p.BirthDate)
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				c.JSON(http.StatusConflict, gin.H{"error": "Username is already taken"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update profile"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"data": p})
	}
}
