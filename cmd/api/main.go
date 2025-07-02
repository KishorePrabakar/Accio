package main

import (
	"accio/internal/config"
	"accio/internal/handlers"
	"accio/internal/store"
	"database/sql"
	"log"
	"net/http"

	_ "github.com/lib/pq"
	"github.com/rs/cors"
)

func main() {
	cfg := config.Load()

	db, err := sql.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	storage := store.NewStorage(db)
	h := handlers.NewHandler(storage)

	r := http.NewServeMux()
	r.HandleFunc("/api/posts", h.HandlePosts)
	r.HandleFunc("/api/posts/", h.HandlePostByID)
	r.HandleFunc("/api/users", h.HandleUsers)
	r.HandleFunc("/api/users/", h.HandleUserByID)

	handler := cors.AllowAll().Handler(r)

	log.Printf("Server starting on port %s", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, handler))
}
