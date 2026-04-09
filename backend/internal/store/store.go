package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("not found")

type User struct {
	ID           uuid.UUID `json:"id"`
	Name         string    `json:"name"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}

type Project struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description *string   `json:"description,omitempty"`
	OwnerID     uuid.UUID `json:"owner_id"`
	CreatedAt   time.Time `json:"created_at"`
}

type Task struct {
	ID          uuid.UUID  `json:"id"`
	Title       string     `json:"title"`
	Description *string    `json:"description,omitempty"`
	Status      string     `json:"status"`
	Priority    string     `json:"priority"`
	ProjectID   uuid.UUID  `json:"project_id"`
	AssigneeID  *uuid.UUID `json:"assignee_id,omitempty"`
	CreatorID   uuid.UUID  `json:"creator_id"`
	DueDate     *string    `json:"due_date,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type Store struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func (s *Store) CreateUser(ctx context.Context, name, email, hash string) (*User, error) {
	const q = `
		INSERT INTO users (name, email, password_hash)
		VALUES ($1, $2, $3)
		RETURNING id, name, email, password_hash, created_at`
	var u User
	err := s.pool.QueryRow(ctx, q, name, email, hash).Scan(
		&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (s *Store) UserByEmail(ctx context.Context, email string) (*User, error) {
	const q = `SELECT id, name, email, password_hash, created_at FROM users WHERE email = $1`
	var u User
	err := s.pool.QueryRow(ctx, q, email).Scan(
		&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &u, err
}

func (s *Store) UserByID(ctx context.Context, id uuid.UUID) (*User, error) {
	const q = `SELECT id, name, email, password_hash, created_at FROM users WHERE id = $1`
	var u User
	err := s.pool.QueryRow(ctx, q, id).Scan(
		&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &u, err
}

const accessibleProjectsWhere = `
	p2.owner_id = $1 OR t.assignee_id = $1 OR t.creator_id = $1`

func (s *Store) CountAccessibleProjects(ctx context.Context, userID uuid.UUID) (int, error) {
	const q = `
		SELECT COUNT(*) FROM (
			SELECT DISTINCT p2.id FROM projects p2
			LEFT JOIN tasks t ON t.project_id = p2.id
			WHERE ` + accessibleProjectsWhere + `
		) x`
	var n int
	err := s.pool.QueryRow(ctx, q, userID).Scan(&n)
	return n, err
}

// ListAccessibleProjects returns all accessible projects (no pagination).
func (s *Store) ListAccessibleProjects(ctx context.Context, userID uuid.UUID) ([]Project, error) {
	return s.ListAccessibleProjectsPaged(ctx, userID, 0, 0)
}

// ListAccessibleProjectsPaged uses offset/limit; if limit <= 0, returns all rows (no LIMIT/OFFSET).
func (s *Store) ListAccessibleProjectsPaged(ctx context.Context, userID uuid.UUID, offset, limit int) ([]Project, error) {
	base := `
		SELECT p.id, p.name, p.description, p.owner_id, p.created_at
		FROM projects p
		WHERE p.id IN (
			SELECT DISTINCT p2.id FROM projects p2
			LEFT JOIN tasks t ON t.project_id = p2.id
			WHERE ` + accessibleProjectsWhere + `
		)
		ORDER BY p.created_at DESC`
	var rows pgx.Rows
	var err error
	if limit > 0 {
		q := base + ` LIMIT $2 OFFSET $3`
		rows, err = s.pool.Query(ctx, q, userID, limit, offset)
	} else {
		rows, err = s.pool.Query(ctx, base, userID)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanProjects(rows)
}

func scanProjects(rows pgx.Rows) ([]Project, error) {
	var out []Project
	for rows.Next() {
		var p Project
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.OwnerID, &p.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) CreateProject(ctx context.Context, name string, description *string, ownerID uuid.UUID) (*Project, error) {
	const q = `
		INSERT INTO projects (name, description, owner_id)
		VALUES ($1, $2, $3)
		RETURNING id, name, description, owner_id, created_at`
	var p Project
	err := s.pool.QueryRow(ctx, q, name, description, ownerID).Scan(
		&p.ID, &p.Name, &p.Description, &p.OwnerID, &p.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (s *Store) ProjectByID(ctx context.Context, id uuid.UUID) (*Project, error) {
	const q = `SELECT id, name, description, owner_id, created_at FROM projects WHERE id = $1`
	var p Project
	err := s.pool.QueryRow(ctx, q, id).Scan(&p.ID, &p.Name, &p.Description, &p.OwnerID, &p.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &p, err
}

func (s *Store) UserCanAccessProject(ctx context.Context, userID, projectID uuid.UUID) (bool, error) {
	const q = `
		SELECT EXISTS (
			SELECT 1 FROM projects p WHERE p.id = $1 AND p.owner_id = $2
			UNION ALL
			SELECT 1 FROM tasks t WHERE t.project_id = $1 AND t.assignee_id = $2
			UNION ALL
			SELECT 1 FROM tasks t WHERE t.project_id = $1 AND t.creator_id = $2
		)`
	var ok bool
	err := s.pool.QueryRow(ctx, q, projectID, userID).Scan(&ok)
	return ok, err
}

func (s *Store) UpdateProject(ctx context.Context, id uuid.UUID, name *string, description *string) (*Project, error) {
	p, err := s.ProjectByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if name != nil {
		p.Name = *name
	}
	if description != nil {
		p.Description = description
	}
	const q = `UPDATE projects SET name = $2, description = $3 WHERE id = $1 RETURNING id, name, description, owner_id, created_at`
	err = s.pool.QueryRow(ctx, q, id, p.Name, p.Description).Scan(
		&p.ID, &p.Name, &p.Description, &p.OwnerID, &p.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Store) DeleteProject(ctx context.Context, id uuid.UUID) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM projects WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func scanTask(row pgx.Row) (*Task, error) {
	var t Task
	var due *time.Time
	err := row.Scan(
		&t.ID, &t.Title, &t.Description, &t.Status, &t.Priority,
		&t.ProjectID, &t.AssigneeID, &t.CreatorID, &due, &t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if due != nil {
		s := due.Format("2006-01-02")
		t.DueDate = &s
	}
	return &t, nil
}

func (s *Store) ListTasks(ctx context.Context, projectID uuid.UUID, status *string, assignee *uuid.UUID) ([]Task, error) {
	return s.ListTasksPaged(ctx, projectID, status, assignee, 0, 0)
}

// ListTasksPaged returns tasks with optional filters; if limit <= 0, no LIMIT/OFFSET.
func (s *Store) ListTasksPaged(ctx context.Context, projectID uuid.UUID, status *string, assignee *uuid.UUID, offset, limit int) ([]Task, error) {
	q := `
		SELECT id, title, description, status::text, priority::text, project_id, assignee_id, creator_id, due_date, created_at, updated_at
		FROM tasks WHERE project_id = $1`
	args := []any{projectID}
	idx := 2
	if status != nil {
		q += fmt.Sprintf(" AND status = $%d::task_status", idx)
		args = append(args, *status)
		idx++
	}
	if assignee != nil {
		q += fmt.Sprintf(" AND assignee_id = $%d", idx)
		args = append(args, *assignee)
		idx++
	}
	q += ` ORDER BY created_at ASC`
	if limit > 0 {
		q += fmt.Sprintf(" LIMIT $%d OFFSET $%d", idx, idx+1)
		args = append(args, limit, offset)
	}
	rows, err := s.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Task
	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *t)
	}
	return out, rows.Err()
}

func (s *Store) CountTasks(ctx context.Context, projectID uuid.UUID, status *string, assignee *uuid.UUID) (int, error) {
	q := `SELECT COUNT(*) FROM tasks WHERE project_id = $1`
	args := []any{projectID}
	idx := 2
	if status != nil {
		q += fmt.Sprintf(" AND status = $%d::task_status", idx)
		args = append(args, *status)
		idx++
	}
	if assignee != nil {
		q += fmt.Sprintf(" AND assignee_id = $%d", idx)
		args = append(args, *assignee)
	}
	var n int
	err := s.pool.QueryRow(ctx, q, args...).Scan(&n)
	return n, err
}

func (s *Store) CreateTask(ctx context.Context, projectID uuid.UUID, title string, description *string, status, priority string, assigneeID *uuid.UUID, creatorID uuid.UUID, due *string) (*Task, error) {
	st := "todo"
	if status != "" {
		st = status
	}
	pr := "medium"
	if priority != "" {
		pr = priority
	}
	const q = `
		INSERT INTO tasks (title, description, status, priority, project_id, assignee_id, creator_id, due_date)
		VALUES ($1, $2, $3::task_status, $4::task_priority, $5, $6, $7, $8)
		RETURNING id, title, description, status::text, priority::text, project_id, assignee_id, creator_id, due_date, created_at, updated_at`
	var dueVal any
	if due != nil && *due != "" {
		dueVal = *due
	}
	return scanTask(s.pool.QueryRow(ctx, q, title, description, st, pr, projectID, assigneeID, creatorID, dueVal))
}

func (s *Store) TaskByID(ctx context.Context, id uuid.UUID) (*Task, error) {
	const q = `
		SELECT id, title, description, status::text, priority::text, project_id, assignee_id, creator_id, due_date, created_at, updated_at
		FROM tasks WHERE id = $1`
	t, err := scanTask(s.pool.QueryRow(ctx, q, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return t, nil
}

// PatchTask contains optional updates. AssigneeSet false + AssigneeID nil means leave unchanged;
// AssigneeSet true with AssigneeID nil means clear assignee. Same pattern for due date.
type PatchTask struct {
	Title       *string
	Description *string
	Status      *string
	Priority    *string
	AssigneeSet bool
	AssigneeID  *uuid.UUID
	DueSet      bool
	DueDate     *string
}

func (s *Store) PatchTask(ctx context.Context, id uuid.UUID, p PatchTask) (*Task, error) {
	cur, err := s.TaskByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if p.Title != nil {
		cur.Title = *p.Title
	}
	if p.Description != nil {
		cur.Description = p.Description
	}
	if p.Status != nil {
		cur.Status = *p.Status
	}
	if p.Priority != nil {
		cur.Priority = *p.Priority
	}
	if p.AssigneeSet {
		cur.AssigneeID = p.AssigneeID
	}
	if p.DueSet {
		cur.DueDate = p.DueDate
	}
	var dueVal any
	if cur.DueDate != nil && *cur.DueDate != "" {
		dueVal = *cur.DueDate
	}
	const q = `
		UPDATE tasks SET
			title = $2,
			description = $3,
			status = $4::task_status,
			priority = $5::task_priority,
			assignee_id = $6,
			due_date = $7
		WHERE id = $1
		RETURNING id, title, description, status::text, priority::text, project_id, assignee_id, creator_id, due_date, created_at, updated_at`
	return scanTask(s.pool.QueryRow(ctx, q, id, cur.Title, cur.Description, cur.Status, cur.Priority, cur.AssigneeID, dueVal))
}

func (s *Store) DeleteTask(ctx context.Context, id uuid.UUID) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM tasks WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) TaskStatsByProject(ctx context.Context, projectID uuid.UUID) (byStatus map[string]int, byAssignee map[string]int, err error) {
	byStatus = make(map[string]int)
	byAssignee = make(map[string]int)
	rows, err := s.pool.Query(ctx, `
		SELECT status::text, COUNT(*) FROM tasks WHERE project_id = $1 GROUP BY status`, projectID)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var st string
		var c int
		if err := rows.Scan(&st, &c); err != nil {
			return nil, nil, err
		}
		byStatus[st] = c
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	rows2, err := s.pool.Query(ctx, `
		SELECT COALESCE(assignee_id::text, 'unassigned'), COUNT(*)
		FROM tasks WHERE project_id = $1
		GROUP BY assignee_id`, projectID)
	if err != nil {
		return nil, nil, err
	}
	defer rows2.Close()
	for rows2.Next() {
		var k string
		var c int
		if err := rows2.Scan(&k, &c); err != nil {
			return nil, nil, err
		}
		byAssignee[k] = c
	}
	return byStatus, byAssignee, rows2.Err()
}
