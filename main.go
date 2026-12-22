package main

import (
	"database/sql"
	"fmt"
	"log"
	"movies-api/database"
	"movies-api/handlers"
	"movies-api/repository"
	"movies-api/service"
	"net/http"
)

func main() {
	//initialized
	dbPath := "data/movies.db"
	db, err := database.OpenDb(dbPath)
	if err != nil {
		log.Fatal("db error:", err)
	}
	err = database.InitializeSchema(db)
	if err != nil {
		log.Fatal("db initialzation error:", err)
	}

	genreRepo := repository.NewSqlGenreRepo(db)
	fmt.Println("Genre repository initialized:", genreRepo)
	genreService := service.NewGenreService(genreRepo)
	genreHandlers := handlers.NewGenreHandlers(genreService)

	//handlers
	http.HandleFunc("GET /api/genres", genreHandlers.List)
	http.HandleFunc("POST /api/genres", genreHandlers.Create)
	http.HandleFunc("GET /api/genres/{id}", genreHandlers.GetByID)
	http.HandleFunc("PATCH /api/genres/{id}", genreHandlers.Update)
	http.HandleFunc("DELETE /api/genres/{id}", genreHandlers.Delete)
	launchActorHandlers(db)
	launchMovieHandlers(db)

	log.Println("Server listening on :8080")

	err = http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal(err)
	}
}

func launchActorHandlers(db *sql.DB) {
	actorRepo := repository.NewSqlActorRepo(db)
	fmt.Println("Actor repository initialized:", actorRepo)

	actorService := service.NewActorService(actorRepo)
	actorHandlers := handlers.NewActorHandlers(actorService)

	// Handlers
	http.HandleFunc("GET /api/actors", actorHandlers.List)
	http.HandleFunc("POST /api/actors", actorHandlers.Create)
	http.HandleFunc("GET /api/actors/{id}", actorHandlers.GetByID)
	http.HandleFunc("PATCH /api/actors/{id}", actorHandlers.Update)
	http.HandleFunc("DELETE /api/actors/{id}", actorHandlers.Delete)
}

func launchMovieHandlers(db *sql.DB) {
	movieRepo := repository.NewSqlMovieRepo(db)
	movieService := service.NewMovieService(movieRepo)
	movieHandlers := handlers.NewMovieHandlers(movieService)

	http.HandleFunc("GET /api/movies", movieHandlers.List)
	http.HandleFunc("GET /api/movies/search", movieHandlers.List)
	http.HandleFunc("GET /api/genres/{id}/movies", movieHandlers.GetByGenreID)
	http.HandleFunc("POST /api/movies", movieHandlers.Create)
	http.HandleFunc("GET /api/movies/{id}", movieHandlers.GetByID)
	http.HandleFunc("GET /api/movies/{id}/actors", movieHandlers.GetActors)
	http.HandleFunc("PATCH /api/movies/{id}", movieHandlers.Update)
	http.HandleFunc("DELETE /api/movies/{id}", movieHandlers.Delete)
}

