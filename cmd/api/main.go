package main

import (
	"log"
	"net/http"
	"os"
	"github.com/LucasOy1/go-todo-api/internal/handler"
	"github.com/LucasOy1/go-todo-api/internal/repository"
	"github.com/go-chi/chi/v5"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("arquivo .env não encontrado, usando variáveis do sistema")
	}
	dsn := os.Getenv("DATABASE_URL")
	db, err := repository.NewPostgresDB(dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err := repository.RunMigrations(db); err != nil {
		log.Fatal(err)
	}

	taskRepo := repository.NewTaskRepository(db)
	taskHandler := handler.NewTaskHandler(taskRepo)

	r := chi.NewRouter()
	r.Post("/tasks", taskHandler.Create)
	r.Get("/tasks", taskHandler.GetAll)
	r.Get("/tasks/{id}", taskHandler.GetByID)
	r.Put("/tasks/{id}", taskHandler.Update)
	r.Delete("/tasks/{id}", taskHandler.Delete)

	log.Println("Server iniciando em :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
