package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/taskflow/backend/internal/auth"
	"github.com/taskflow/backend/internal/middleware"
	"github.com/taskflow/backend/internal/response"
	"github.com/taskflow/backend/internal/store"
	"golang.org/x/crypto/bcrypt"
)

const bcryptCost = 12

type Handler struct {
	Store     *store.Store
	JWTSecret []byte
	JWTExpiry time.Duration
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.ValidationFailed(w, map[string]string{"_body": "invalid JSON"})
		return
	}
	fields := map[string]string{}
	if strings.TrimSpace(body.Name) == "" {
		fields["name"] = "is required"
	}
	if strings.TrimSpace(body.Email) == "" {
		fields["email"] = "is required"
	}
	if body.Password == "" {
		fields["password"] = "is required"
	} else if len(body.Password) < 8 {
		fields["password"] = "must be at least 8 characters"
	}
	if len(fields) > 0 {
		response.ValidationFailed(w, fields)
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(body.Password), bcryptCost)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	u, err := h.Store.CreateUser(r.Context(), strings.TrimSpace(body.Name), strings.ToLower(strings.TrimSpace(body.Email)), string(hash))
	if err != nil {
		if isUniqueViolation(err) {
			response.ValidationFailed(w, map[string]string{"email": "already registered"})
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	token, err := auth.SignToken(h.JWTSecret, u.ID, u.Email, h.JWTExpiry)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	response.JSON(w, http.StatusCreated, map[string]any{
		"token": token,
		"user":  publicUser(u),
	})
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.ValidationFailed(w, map[string]string{"_body": "invalid JSON"})
		return
	}
	fields := map[string]string{}
	if strings.TrimSpace(body.Email) == "" {
		fields["email"] = "is required"
	}
	if body.Password == "" {
		fields["password"] = "is required"
	}
	if len(fields) > 0 {
		response.ValidationFailed(w, fields)
		return
	}
	u, err := h.Store.UserByEmail(r.Context(), strings.ToLower(strings.TrimSpace(body.Email)))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			response.Error(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(body.Password)) != nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	token, err := auth.SignToken(h.JWTSecret, u.ID, u.Email, h.JWTExpiry)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	response.JSON(w, http.StatusOK, map[string]any{
		"token": token,
		"user":  publicUser(u),
	})
}

func publicUser(u *store.User) map[string]any {
	return map[string]any{
		"id":         u.ID.String(),
		"name":       u.Name,
		"email":      u.Email,
		"created_at": u.CreatedAt.UTC().Format(time.RFC3339Nano),
	}
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func (h *Handler) ListProjects(w http.ResponseWriter, r *http.Request) {
	uid, _ := middleware.UserID(r)
	usePage, page, limit, offset, fieldErr := paginationFromRequest(r)
	if fieldErr != nil {
		response.ValidationFailed(w, fieldErr)
		return
	}
	var list []store.Project
	var total int
	var err error
	if usePage {
		total, err = h.Store.CountAccessibleProjects(r.Context(), uid)
		if err != nil {
			response.Error(w, http.StatusInternalServerError, "internal error")
			return
		}
		list, err = h.Store.ListAccessibleProjectsPaged(r.Context(), uid, offset, limit)
	} else {
		list, err = h.Store.ListAccessibleProjects(r.Context(), uid)
		total = len(list)
	}
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	if list == nil {
		list = []store.Project{}
	}
	out := make([]map[string]any, 0, len(list))
	for i := range list {
		out = append(out, projectJSON(&list[i]))
	}
	body := map[string]any{"projects": out}
	if usePage {
		body["page"] = page
		body["limit"] = limit
		body["total"] = total
	}
	response.JSON(w, http.StatusOK, body)
}

func projectJSON(p *store.Project) map[string]any {
	m := map[string]any{
		"id":         p.ID.String(),
		"name":       p.Name,
		"owner_id":   p.OwnerID.String(),
		"created_at": p.CreatedAt.UTC().Format(time.RFC3339Nano),
	}
	if p.Description != nil {
		m["description"] = *p.Description
	}
	return m
}

func (h *Handler) CreateProject(w http.ResponseWriter, r *http.Request) {
	uid, _ := middleware.UserID(r)
	var body struct {
		Name        string  `json:"name"`
		Description *string `json:"description"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.ValidationFailed(w, map[string]string{"_body": "invalid JSON"})
		return
	}
	fields := map[string]string{}
	if strings.TrimSpace(body.Name) == "" {
		fields["name"] = "is required"
	}
	if len(fields) > 0 {
		response.ValidationFailed(w, fields)
		return
	}
	name := strings.TrimSpace(body.Name)
	p, err := h.Store.CreateProject(r.Context(), name, body.Description, uid)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	response.JSON(w, http.StatusCreated, projectJSON(p))
}

func (h *Handler) GetProject(w http.ResponseWriter, r *http.Request) {
	uid, _ := middleware.UserID(r)
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusNotFound, "not found")
		return
	}
	ok, err := h.Store.UserCanAccessProject(r.Context(), uid, id)
	if err != nil || !ok {
		response.Error(w, http.StatusNotFound, "not found")
		return
	}
	p, err := h.Store.ProjectByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	tasks, err := h.Store.ListTasks(r.Context(), id, nil, nil)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	taskObjs := make([]map[string]any, 0, len(tasks))
	for i := range tasks {
		taskObjs = append(taskObjs, taskJSON(&tasks[i]))
	}
	m := projectJSON(p)
	m["tasks"] = taskObjs
	response.JSON(w, http.StatusOK, m)
}

func (h *Handler) UpdateProject(w http.ResponseWriter, r *http.Request) {
	uid, _ := middleware.UserID(r)
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusNotFound, "not found")
		return
	}
	p, err := h.Store.ProjectByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	if p.OwnerID != uid {
		response.Error(w, http.StatusForbidden, "forbidden")
		return
	}
	var body struct {
		Name        *string `json:"name"`
		Description *string `json:"description"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.ValidationFailed(w, map[string]string{"_body": "invalid JSON"})
		return
	}
	if body.Name != nil && strings.TrimSpace(*body.Name) == "" {
		response.ValidationFailed(w, map[string]string{"name": "cannot be empty"})
		return
	}
	var name *string
	if body.Name != nil {
		n := strings.TrimSpace(*body.Name)
		name = &n
	}
	up, err := h.Store.UpdateProject(r.Context(), id, name, body.Description)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	response.JSON(w, http.StatusOK, projectJSON(up))
}

func (h *Handler) DeleteProject(w http.ResponseWriter, r *http.Request) {
	uid, _ := middleware.UserID(r)
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusNotFound, "not found")
		return
	}
	p, err := h.Store.ProjectByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	if p.OwnerID != uid {
		response.Error(w, http.StatusForbidden, "forbidden")
		return
	}
	if err := h.Store.DeleteProject(r.Context(), id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func taskJSON(t *store.Task) map[string]any {
	m := map[string]any{
		"id":         t.ID.String(),
		"title":      t.Title,
		"status":     t.Status,
		"priority":   t.Priority,
		"project_id": t.ProjectID.String(),
		"creator_id": t.CreatorID.String(),
		"created_at": t.CreatedAt.UTC().Format(time.RFC3339Nano),
		"updated_at": t.UpdatedAt.UTC().Format(time.RFC3339Nano),
	}
	if t.Description != nil {
		m["description"] = *t.Description
	}
	if t.AssigneeID != nil {
		m["assignee_id"] = t.AssigneeID.String()
	} else {
		m["assignee_id"] = nil
	}
	if t.DueDate != nil {
		m["due_date"] = *t.DueDate
	}
	return m
}

func (h *Handler) ListTasks(w http.ResponseWriter, r *http.Request) {
	uid, _ := middleware.UserID(r)
	pid, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusNotFound, "not found")
		return
	}
	ok, err := h.Store.UserCanAccessProject(r.Context(), uid, pid)
	if err != nil || !ok {
		response.Error(w, http.StatusNotFound, "not found")
		return
	}
	var status *string
	if s := r.URL.Query().Get("status"); s != "" {
		if !validStatus(s) {
			response.ValidationFailed(w, map[string]string{"status": "invalid"})
			return
		}
		status = &s
	}
	var assignee *uuid.UUID
	if a := r.URL.Query().Get("assignee"); a != "" {
		id, err := uuid.Parse(a)
		if err != nil {
			response.ValidationFailed(w, map[string]string{"assignee": "invalid uuid"})
			return
		}
		assignee = &id
	}
	usePage, page, limit, offset, fieldErr := paginationFromRequest(r)
	if fieldErr != nil {
		response.ValidationFailed(w, fieldErr)
		return
	}
	var tasks []store.Task
	var total int
	if usePage {
		total, err = h.Store.CountTasks(r.Context(), pid, status, assignee)
		if err != nil {
			response.Error(w, http.StatusInternalServerError, "internal error")
			return
		}
		tasks, err = h.Store.ListTasksPaged(r.Context(), pid, status, assignee, offset, limit)
	} else {
		tasks, err = h.Store.ListTasks(r.Context(), pid, status, assignee)
		total = len(tasks)
	}
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	if tasks == nil {
		tasks = []store.Task{}
	}
	out := make([]map[string]any, 0, len(tasks))
	for i := range tasks {
		out = append(out, taskJSON(&tasks[i]))
	}
	body := map[string]any{"tasks": out}
	if usePage {
		body["page"] = page
		body["limit"] = limit
		body["total"] = total
	}
	response.JSON(w, http.StatusOK, body)
}

func validStatus(s string) bool {
	switch s {
	case "todo", "in_progress", "done":
		return true
	default:
		return false
	}
}

func validPriority(s string) bool {
	switch s {
	case "low", "medium", "high":
		return true
	default:
		return false
	}
}

// paginationFromRequest returns usePagination true when ?page= or ?limit= is present.
func paginationFromRequest(r *http.Request) (use bool, page, limit, offset int, fields map[string]string) {
	q := r.URL.Query()
	_, hasPage := q["page"]
	_, hasLimit := q["limit"]
	if !hasPage && !hasLimit {
		return false, 0, 0, 0, nil
	}
	page = 1
	limit = 20
	if hasPage {
		p, err := strconv.Atoi(q.Get("page"))
		if err != nil || p < 1 {
			return true, 0, 0, 0, map[string]string{"page": "invalid"}
		}
		page = p
	}
	if hasLimit {
		l, err := strconv.Atoi(q.Get("limit"))
		if err != nil || l < 1 {
			return true, 0, 0, 0, map[string]string{"limit": "invalid"}
		}
		if l > 100 {
			l = 100
		}
		limit = l
	}
	offset = (page - 1) * limit
	return true, page, limit, offset, nil
}

func (h *Handler) CreateTask(w http.ResponseWriter, r *http.Request) {
	uid, _ := middleware.UserID(r)
	pid, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusNotFound, "not found")
		return
	}
	ok, err := h.Store.UserCanAccessProject(r.Context(), uid, pid)
	if err != nil || !ok {
		response.Error(w, http.StatusNotFound, "not found")
		return
	}
	var body struct {
		Title       string  `json:"title"`
		Description *string `json:"description"`
		Status      string  `json:"status"`
		Priority    string  `json:"priority"`
		AssigneeID  *string `json:"assignee_id"`
		DueDate     *string `json:"due_date"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.ValidationFailed(w, map[string]string{"_body": "invalid JSON"})
		return
	}
	fields := map[string]string{}
	if strings.TrimSpace(body.Title) == "" {
		fields["title"] = "is required"
	}
	if body.Status != "" && !validStatus(body.Status) {
		fields["status"] = "invalid"
	}
	if body.Priority != "" && !validPriority(body.Priority) {
		fields["priority"] = "invalid"
	}
	if len(fields) > 0 {
		response.ValidationFailed(w, fields)
		return
	}
	var assignee *uuid.UUID
	if body.AssigneeID != nil && *body.AssigneeID != "" {
		id, err := uuid.Parse(*body.AssigneeID)
		if err != nil {
			response.ValidationFailed(w, map[string]string{"assignee_id": "invalid uuid"})
			return
		}
		assignee = &id
	}
	title := strings.TrimSpace(body.Title)
	t, err := h.Store.CreateTask(r.Context(), pid, title, body.Description, body.Status, body.Priority, assignee, uid, body.DueDate)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	response.JSON(w, http.StatusCreated, taskJSON(t))
}

func (h *Handler) PatchTask(w http.ResponseWriter, r *http.Request) {
	uid, _ := middleware.UserID(r)
	tid, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusNotFound, "not found")
		return
	}
	task, err := h.Store.TaskByID(r.Context(), tid)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	ok, err := h.Store.UserCanAccessProject(r.Context(), uid, task.ProjectID)
	if err != nil || !ok {
		response.Error(w, http.StatusNotFound, "not found")
		return
	}
	var raw map[string]json.RawMessage
	if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
		response.ValidationFailed(w, map[string]string{"_body": "invalid JSON"})
		return
	}
	var patch store.PatchTask
	if v, ok := raw["title"]; ok {
		var s string
		if err := json.Unmarshal(v, &s); err != nil || strings.TrimSpace(s) == "" {
			response.ValidationFailed(w, map[string]string{"title": "invalid"})
			return
		}
		t := strings.TrimSpace(s)
		patch.Title = &t
	}
	if v, ok := raw["description"]; ok {
		if string(v) == "null" {
			empty := ""
			patch.Description = &empty
		} else {
			var s string
			if err := json.Unmarshal(v, &s); err != nil {
				response.ValidationFailed(w, map[string]string{"description": "invalid"})
				return
			}
			patch.Description = &s
		}
	}
	if v, ok := raw["status"]; ok {
		var s string
		if err := json.Unmarshal(v, &s); err != nil || !validStatus(s) {
			response.ValidationFailed(w, map[string]string{"status": "invalid"})
			return
		}
		patch.Status = &s
	}
	if v, ok := raw["priority"]; ok {
		var s string
		if err := json.Unmarshal(v, &s); err != nil || !validPriority(s) {
			response.ValidationFailed(w, map[string]string{"priority": "invalid"})
			return
		}
		patch.Priority = &s
	}
	if _, ok := raw["assignee_id"]; ok {
		patch.AssigneeSet = true
		if raw["assignee_id"] == nil || string(raw["assignee_id"]) == "null" {
			patch.AssigneeID = nil
		} else {
			var s string
			if err := json.Unmarshal(raw["assignee_id"], &s); err != nil {
				response.ValidationFailed(w, map[string]string{"assignee_id": "invalid"})
				return
			}
			if s == "" {
				patch.AssigneeID = nil
			} else {
				id, err := uuid.Parse(s)
				if err != nil {
					response.ValidationFailed(w, map[string]string{"assignee_id": "invalid uuid"})
					return
				}
				patch.AssigneeID = &id
			}
		}
	}
	if _, ok := raw["due_date"]; ok {
		patch.DueSet = true
		if raw["due_date"] == nil || string(raw["due_date"]) == "null" {
			patch.DueDate = nil
		} else {
			var s string
			if err := json.Unmarshal(raw["due_date"], &s); err != nil {
				response.ValidationFailed(w, map[string]string{"due_date": "invalid"})
				return
			}
			patch.DueDate = &s
		}
	}
	out, err := h.Store.PatchTask(r.Context(), tid, patch)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	response.JSON(w, http.StatusOK, taskJSON(out))
}

func (h *Handler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	uid, _ := middleware.UserID(r)
	tid, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusNotFound, "not found")
		return
	}
	task, err := h.Store.TaskByID(r.Context(), tid)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	proj, err := h.Store.ProjectByID(r.Context(), task.ProjectID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	if proj.OwnerID != uid && task.CreatorID != uid {
		response.Error(w, http.StatusForbidden, "forbidden")
		return
	}
	if err := h.Store.DeleteTask(r.Context(), tid); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) ProjectStats(w http.ResponseWriter, r *http.Request) {
	uid, _ := middleware.UserID(r)
	pid, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusNotFound, "not found")
		return
	}
	ok, err := h.Store.UserCanAccessProject(r.Context(), uid, pid)
	if err != nil || !ok {
		response.Error(w, http.StatusNotFound, "not found")
		return
	}
	byStatus, byAssignee, err := h.Store.TaskStatsByProject(r.Context(), pid)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	response.JSON(w, http.StatusOK, map[string]any{
		"by_status":   byStatus,
		"by_assignee": byAssignee,
	})
}
