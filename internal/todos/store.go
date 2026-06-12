package todos

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Task struct {
	ID        int       `json:"id"`
	UserID    int       `json:"user_id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
}
type Store struct {
	db *pgxpool.Pool
}

func NewStore(db *pgxpool.Pool) *Store {
	return &Store{db: db}
}

func (s *Store) Create(ctx context.Context, userID int, title string) (Task, error) {
	var task Task
	err := s.db.QueryRow(ctx,
		`INSERT INTO tasks (user_id, title) VALUES ($1, $2)
		RETURNING id, user_id, title, done, created_at`,
		userID, title).Scan(&task.ID, &task.UserID, &task.Title, &task.Done, &task.CreatedAt)
	return task, err
}
func (s *Store) ListByUser(ctx context.Context, userID int) ([]Task, error) {
	rows, err := s.db.Query(ctx, `
	SELECT id, user_id, title, done, created_at FROM tasks
	WHERE user_id = $1`,
		userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	tasks := []Task{}
	for rows.Next() {
		var t Task
		err := rows.Scan(
			&t.ID,
			&t.UserID,
			&t.Title,
			&t.Done,
			&t.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, nil
}
func (s *Store) Toggle(ctx context.Context, taskID int, userID int) error {
	_, err := s.db.Exec(ctx, `UPDATE tasks SET done = NOT done WHERE id = $1 AND user_id = $2`,
		taskID, userID)
	return err
}
func (s *Store) UpdateTitle(ctx context.Context, taskID int, userID int, title string) error {
	_, err := s.db.Exec(ctx, `
	UPDATE tasks SET title = $1 WHERE id = $2 AND user_id = $3`, title, taskID, userID)
	return err
}
func (s *Store) Delete(ctx context.Context, taskID int, userID int) error {
	_, err := s.db.Exec(ctx, `
	DELETE FROM tasks WHERE id = $1 AND user_id = $2`, taskID, userID)
	return err
}
