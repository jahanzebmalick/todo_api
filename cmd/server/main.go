package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"

	"todo_api/internal/db"
	"todo_api/internal/todos"
	"todo_api/internal/users"
)

func main() {
	ctx := context.Background()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://todo:dev_password@localhost:5432/todo"
	}
	if err := db.Init(ctx, dsn); err != nil {
		log.Fatal("db init:", err)
	}
	if err := db.RunMigrations(ctx, "migrations"); err != nil {
		log.Fatal("migrations:", err)
	}
	todoStore := todos.NewStore(db.Pool)
	todoHandlers := todos.NewHandlers(todoStore)

	r := chi.NewRouter()
	r.Route("/api", func(r chi.Router) {
		r.Post("/signup", users.SignupHandler)
		r.Post("/login", users.LoginHandler)

		r.Group(func(r chi.Router) {
			r.Use(users.RequireAuth)
			r.Post("/logout", users.LogoutHandler)
			r.Post("/tasks", todoHandlers.Create)
			r.Get("/tasks", todoHandlers.ListMine)
			r.Patch("/tasks/{id}", todoHandlers.Toggle)
			r.Delete("/tasks/{id}", todoHandlers.Delete)
		})

	})
	log.Println("server starting on: 8080")
	http.ListenAndServe(":8080", r)
}
