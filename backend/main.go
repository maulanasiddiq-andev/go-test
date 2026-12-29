package main

import (
	"context"
	"log"
	"os"

	"backend/routes"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		log.Fatal("DB_URL is required")
	}

	db, err := pgxpool.New(context.Background(), dbURL)
	if err != nil {
		log.Fatal("Unable to connect to database: ", err)
	}
	defer db.Close()

	if err := db.Ping(context.Background()); err != nil {
		log.Fatal("Database ping failed: ", err)
	}

	router := gin.Default()

	routes.RegisterAuthRoutes(router, db)
	routes.RegisterUserRoutes(router, db)
	routes.RegisterRoleRoutes(router, db)
	routes.RegisterSessionRoutes(router, db)
	routes.RegisterProfileRoutes(router, db)

	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
