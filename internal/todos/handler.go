package todos

import (
	"encoding/json"
	"net/http"
	"strconv"
	"todo_api/internal/users"

	"github.com/go-chi/chi/v5"
)

type Handlers struct {
	store *Store
}

func NewHandlers(store *Store) *Handlers {
	return &Handlers{
		store: store,
	}
}
func (h *Handlers) Create(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title string `json:"title"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	if req.Title == "" {
		http.Error(w, "title required", http.StatusBadRequest)
		return
	}
	userID, _ := users.UserIDFromContext(r.Context())
	task, err := h.store.Create(r.Context(), userID, req.Title)
	if err != nil {
		http.Error(w, "insert failed", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(task)
}
func (h *Handlers) ListMine(w http.ResponseWriter, r *http.Request) {
	uid, _ := users.UserIDFromContext(r.Context())

	tasks, err := h.store.ListByUser(r.Context(), uid)
	if err != nil {
		http.Error(w, "query failed", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tasks)
}
func (h *Handlers) Toggle(w http.ResponseWriter, r *http.Request) {
	idstr := chi.URLParam(r, "id")
	taskID, err := strconv.Atoi(idstr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	userID, _ := users.UserIDFromContext(r.Context())
	err = h.store.Toggle(r.Context(), taskID, userID)
	if err != nil {
		http.Error(w, "update failed", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
func (h *Handlers) Delete(w http.ResponseWriter, r *http.Request) {
	idstr := chi.URLParam(r, "id")
	taskID, err := strconv.Atoi(idstr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	userID, _ := users.UserIDFromContext(r.Context())
	err = h.store.Delete(r.Context(), taskID, userID)
	if err != nil {
		http.Error(w, "Delete failed", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
