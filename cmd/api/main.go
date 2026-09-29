package main

import (
	"context"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"time"

	"github.com/joho/godotenv"

	"tasks-api/internal/config"
	"tasks-api/internal/database"
	"tasks-api/internal/handlers"
)

func main() {
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Fatalf("load .env: %v", err)
	}

	cfg, err := config.Load()

	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	db, err := database.Connect(ctx, cfg.DB)

	cancel()

	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	taskStore := database.NewTaskStore(db)
	tasksHandler := handlers.NewHandler(taskStore)
	
	mux := http.NewServeMux()

	mux.HandleFunc("GET /tasks", tasksHandler.GetAllTasks)
	mux.HandleFunc("POST /tasks", tasksHandler.CreateTask)
	mux.HandleFunc("GET /tasks/{id}", tasksHandler.GetTask)
	mux.HandleFunc("PUT /tasks/{id}", tasksHandler.UpdateTask)
	mux.HandleFunc("DELETE /tasks/{id}", tasksHandler.DeleteTask)

	err = http.ListenAndServe(":"+cfg.ServerPort, loggingMiddleware(mux))
	
	if err != nil {
		log.Fatal(err)
	}
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s %s", r.Method, r.URL.Path, r.RemoteAddr)
		next.ServeHTTP(w, r)
	})
}
