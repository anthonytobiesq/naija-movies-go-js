package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	"github.com/anthonytobiesq/naija-movies/data"
	"github.com/anthonytobiesq/naija-movies/handlers"
	"github.com/anthonytobiesq/naija-movies/logger"
	"github.com/joho/godotenv"
)

// initialize function for logger
func initializeLogger() *logger.Logger {
	logInstance, err := logger.NewLogger("movie.log")
	if err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}

	return logInstance
}

func main() {

	logInstance := initializeLogger()
	defer logInstance.Close()

	if err := godotenv.Load(); err != nil {
		logInstance.Error("Failed to load .env file", err)
		log.Fatalf("Failed to load .env file: %v", err)
	}

	dbConnStr := os.Getenv("DATABASE_URL")
	if dbConnStr == "" {
		logInstance.Error("DATABASE_URL not set in environment", nil)
		log.Fatal("DATABASE_URL not set in environment")
	}

	db, err := sql.Open("postgres", dbConnStr)
	if err != nil {
		logInstance.Error("Failed to connect to database", err)
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Initialize repositories and handlers
	movieRepo, err := data.NewMovieRepository(db, logInstance)
	if err != nil {
		logInstance.Error("Failed to initialize movie repository", err)
		log.Fatalf("Failed to initialize movie repository: %v", err)
	}

	movieHandler := handlers.NewMovieHandler(logInstance, movieRepo)

	// Set up routes
	http.HandleFunc("/api/movies/random", movieHandler.GetRandomMovies)
	http.HandleFunc("/api/movies/top", movieHandler.GetTopMovies)
	http.HandleFunc("/api/movies/search", movieHandler.SearchMovies)
	http.HandleFunc("/api/movies/", movieHandler.GetMovie)
	http.HandleFunc("/api/genres", movieHandler.GetGenres)
	http.HandleFunc("/api/account/register", movieHandler.GetGenres)
	http.HandleFunc("/api/account/authenticate", movieHandler.GetGenres)

	fileServer := http.FileServer(http.Dir("public"))
	http.Handle("/", fileServer)

	const addr = ":8080"
	logInstance.Info("Starting server on" + addr)
	err = http.ListenAndServe(addr, nil)
	if err != nil {
		logInstance.Error("Failed to start server", err)
		log.Fatalf("Failed to start server: %v", err)
	}

}
