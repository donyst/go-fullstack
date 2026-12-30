// Package httpapi là tầng vận chuyển: parse request -> gọi core -> encode response.
// Không đặt nghiệp vụ ở đây.
package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/example/go-fullstack-template/internal/core"
)

// Server giữ dependency cho các HTTP handler.
type Server struct {
	svc *core.Service
	log *slog.Logger
}

// NewServer dựng Server từ core.Service và logger.
func NewServer(svc *core.Service, log *slog.Logger) *Server {
	return &Server{svc: svc, log: log}
}

// Routes dùng ServeMux của stdlib với method + wildcard (Go 1.22+).
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.handleHealth)
	mux.HandleFunc("POST /v1/users", s.handleCreateUser)
	mux.HandleFunc("GET /v1/users/{id}", s.handleGetUser)
	return s.withRecover(mux)
}

type createUserRequest struct {
	Email string `json:"email"`
	Name  string `json:"name"`
}

func (s *Server) handleCreateUser(w http.ResponseWriter, r *http.Request) {
	var in createUserRequest
	// http.MaxBytesReader chặn request body khổng lồ trước khi parse.
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&in); err != nil {
		s.writeError(w, http.StatusBadRequest, "body JSON không hợp lệ")
		return
	}
	u, err := s.svc.Create(r.Context(), in.Email, in.Name)
	switch {
	case errors.Is(err, core.ErrInvalidEmail):
		s.writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	case err != nil:
		s.log.Error("create user", "err", err)
		s.writeError(w, http.StatusInternalServerError, "lỗi server")
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusCreated)
	// Encoder tự stream, không marshal ra []byte trước.
	_ = json.NewEncoder(w).Encode(map[string]any{
		"id":         u.ID.String(),
		"email":      u.Email,
		"name":       u.Name,
		"created_at": u.CreatedAt.UTC().Format(time.RFC3339),
	})
}

func (s *Server) handleGetUser(w http.ResponseWriter, r *http.Request) {
	u, err := s.svc.Get(r.Context(), core.UserID(r.PathValue("id")))
	switch {
	case errors.Is(err, core.ErrUserNotFound):
		s.writeError(w, http.StatusNotFound, "không tìm thấy user")
		return
	case err != nil:
		s.log.Error("get user", "err", err, "id", r.PathValue("id"))
		s.writeError(w, http.StatusInternalServerError, "lỗi server")
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]any{"id": u.ID.String(), "email": u.Email, "name": u.Name})
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte("ok\n"))
}

func (s *Server) writeError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

// withRecover đổi panic thành 500 và log stack, server không chết vì một request.
func (s *Server) withRecover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				s.log.Error("panic", "value", rec, "path", r.URL.Path)
				s.writeError(w, http.StatusInternalServerError, "lỗi server")
			}
		}()
		next.ServeHTTP(w, r)
	})
}
