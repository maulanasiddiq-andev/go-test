// ================
// package main

// import (
// 	"net/http"

// 	"github.com/gin-gonic/gin"
// )

// func main() {
// 	router := gin.Default()

// 	router.GET("/ping", func(c *gin.Context) {
// 		c.JSON(http.StatusOK, gin.H{
// 			"message": "pong",
// 		})
// 	})

// 	// Listens on 0.0.0.0:8080 by default
// 	router.Run()
// }

// ================
// package main

// import (
// 	"backend/routes"

// 	"github.com/gin-gonic/gin"
// )

// func main() {
// 	router := gin.Default()

// 	routes.RegisterUserRoutes(router)
// 	routes.RegisterRoleRoutes(router)

// 	router.Run(":8080")
// }

// ================
// package main

// import (
// 	"context"
// 	"log"
// 	"os"

// 	"backend/routes"

// 	"github.com/gin-gonic/gin"
// 	"github.com/jackc/pgx/v5/pgxpool"
// )

// func main() {
// 	// Uses DB_URL environment variable, or falls back to the local string
// 	dbURL := os.Getenv("DB_URL")
// 	if dbURL == "" {
// 		dbURL = "postgres://postgres:postgres@localhost:5432/test_db?sslmode=disable"
// 	}

// 	db, err := pgxpool.New(context.Background(), dbURL)
// 	if err != nil {
// 		log.Fatal("Unable to connect to database:", err)
// 	}
// 	defer db.Close()

// 	// Verify the database is reachable
// 	if err := db.Ping(context.Background()); err != nil {
// 		log.Fatal("Database ping failed:", err)
// 	}

// 	router := gin.Default()

// 	routes.RegisterAuthRoutes(router, db)
// 	routes.RegisterUserRoutes(router, db)
// 	routes.RegisterRoleRoutes(router, db)

// 	router.Run(":8080")
// }

// ================
package main

import (
	"context"
	"log"
	"os"
	"time"

	"backend/routes"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	// Uses DB_URL environment variable, or falls back to the local string
	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:postgres@localhost:5432/test_db?sslmode=disable"
	}

	db, err := pgxpool.New(context.Background(), dbURL)
	if err != nil {
		log.Fatal("Unable to connect to database:", err)
	}
	defer db.Close()

	// Verify the database is reachable
	if err := db.Ping(context.Background()); err != nil {
		log.Fatal("Database ping failed:", err)
	}

	router := gin.Default()

	// Configure CORS middleware BEFORE registering routes
	router.Use(cors.New(cors.Config{
		AllowAllOrigins: true,
		AllowMethods:    []string{"*"},
		AllowHeaders:    []string{"*"},
		ExposeHeaders:   []string{"*"},
		MaxAge:          12 * time.Hour,
	}))

	routes.RegisterAuthRoutes(router, db)
	routes.RegisterUserRoutes(router, db)
	routes.RegisterRoleRoutes(router, db)
	routes.RegisterSessionRoutes(router, db)
	routes.RegisterProfileRoutes(router, db)

	router.Run(":8080")
}