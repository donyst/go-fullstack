// Package httpapi là tầng vận chuyển: parse request -> gọi core -> encode response.
// Không đặt nghiệp vụ ở đây.
package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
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
	mux.HandleFunc("GET /v1/users", s.handleListUsers)
	mux.HandleFunc("GET /v1/users/{id}", s.handleGetUser)
	return s.withRecover(mux)
}

// userDTO là định dạng trả ra ngoài. Dùng struct thay map[string]any vì encode
// map đi qua reflection (profil của template cho thấy reflect.unsafe_New chiếm
// ~19% alloc_objects) và vì struct tự khai báo hợp đồng của API.
type userDTO struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	Name      string `json:"name"`
	CreatedAt string `json:"created_at,omitempty"`
}

func toDTO(u core.User, withTime bool) userDTO {
	d := userDTO{ID: u.ID.String(), Email: u.Email, Name: u.Name}
	if withTime {
		d.CreatedAt = u.CreatedAt.UTC().Format(time.RFC3339)
	}
	return d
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
	case errors.Is(err, core.ErrDuplicateEmail):
		s.writeError(w, http.StatusConflict, err.Error())
		return
	case err != nil:
		s.log.Error("create user", "err", err)
		s.writeError(w, http.StatusInternalServerError, "lỗi server")
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusCreated)
	// Encoder tự stream, không marshal ra []byte trước.
	_ = json.NewEncoder(w).Encode(toDTO(u, true))
}

// handleListUsers là call site thật duy nhất của core.Service.List và
// sqlcgen.ListUsers. Không có nó thì List trong interface Store là code chết.
func (s *Server) handleListUsers(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, err := parseInt32(q.Get("limit"), 50)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, "limit phải là số nguyên")
		return
	}
	offset, err := parseInt32(q.Get("offset"), 0)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, "offset phải là số nguyên")
		return
	}

	users, err := s.svc.List(r.Context(), limit, offset)
	switch {
	case errors.Is(err, core.ErrInvalidPaging):
		s.writeError(w, http.StatusBadRequest, "limit phải trong 1..200, offset >= 0")
		return
	case err != nil:
		s.log.Error("list users", "err", err)
		s.writeError(w, http.StatusInternalServerError, "lỗi server")
		return
	}

	out := make([]userDTO, 0, len(users))
	for _, u := range users {
		out = append(out, toDTO(u, true))
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(struct {
		Users []userDTO `json:"users"`
		Count int       `json:"count"`
	}{Users: out, Count: len(out)})
}

func parseInt32(raw string, def int32) (int32, error) {
	if raw == "" {
		return def, nil
	}
	n, err := strconv.ParseInt(raw, 10, 32)
	if err != nil {
		return 0, err
	}
	return int32(n), nil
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
	_ = json.NewEncoder(w).Encode(toDTO(u, false))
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
