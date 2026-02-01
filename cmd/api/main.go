package main

import (
	"context"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"log"
	"net/http"
	"os"
	"todo1/internal/api"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("no .env file found, using system env")
	}

	r := chi.NewRouter()

	ctx := context.Background()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	api.RegisterRoutes(r, pool)

	log.Fatal(http.ListenAndServe(":8080", r))

}
