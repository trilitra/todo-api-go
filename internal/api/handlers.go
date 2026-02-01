package api

import (
	"encoding/json"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type Task struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateTaskRequest struct {
	Title string `json:"title"`
}

type UpdateTaskRequest struct {
	Title *string `json:"title"`
	Done  *bool   `json:"done"`
}

func writeJSONError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func RegisterRoutes(r chi.Router, pool *pgxpool.Pool) {
	r.Get("/tasks", func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		rows, err := pool.Query(ctx, "SELECT id, title, done, created_at FROM tasks ORDER BY id")
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		tasks := make([]Task, 0)
		for rows.Next() {
			var task Task
			if err := rows.Scan(&task.ID, &task.Title, &task.Done, &task.CreatedAt); err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			tasks = append(tasks, task)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(tasks)
	})

	r.Post("/tasks", func(w http.ResponseWriter, r *http.Request) {
		var req CreateTaskRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid json")
			return
		}

		title := strings.TrimSpace(req.Title)
		if title == "" || len(title) > 200 {
			writeJSONError(w, http.StatusUnprocessableEntity, "title is required and must be <= 200 chars")
			return
		}

		ctx := r.Context()

		var task Task
		err := pool.QueryRow(ctx,
			"INSERT INTO tasks (title) VALUES ($1) RETURNING id, title, done, created_at",
			title,
		).Scan(&task.ID, &task.Title, &task.Done, &task.CreatedAt)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(task)
	})

	r.Put("/tasks/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
		if err != nil || id <= 0 {
			writeJSONError(w, http.StatusBadRequest, "invalid id")
			return
		}

		var req UpdateTaskRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid json")
			return
		}

		if req.Title != nil {
			title := strings.TrimSpace(*req.Title)
			if title == "" || len(title) > 200 {
				writeJSONError(w, http.StatusUnprocessableEntity, "title is required and must be <= 200 chars")
				return
			}
			*req.Title = title
		}

		ctx := r.Context()

		var task Task

		err = pool.QueryRow(ctx,
			`UPDATE tasks
				SET title = COALESCE($1, title),
					done = COALESCE($2, done)
				WHERE id = $3
				RETURNING id, title, done, created_at`,
			req.Title, req.Done, id,
		).Scan(&task.ID, &task.Title, &task.Done, &task.CreatedAt)
		if err != nil {
			if err == pgx.ErrNoRows {
				writeJSONError(w, http.StatusNotFound, "task not found")
				return
			}
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(task)
	})

	r.Delete("/tasks/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
		if err != nil || id <= 0 {
			writeJSONError(w, http.StatusBadRequest, "invalid id")
			return
		}

		ctx := r.Context()

		var deletedID int64
		err = pool.QueryRow(ctx, "DELETE FROM tasks WHERE id = $1 RETURNING id", id).Scan(&deletedID)
		if err != nil {
			if err == pgx.ErrNoRows {
				writeJSONError(w, http.StatusNotFound, "task not found")
				return
			}
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
}
