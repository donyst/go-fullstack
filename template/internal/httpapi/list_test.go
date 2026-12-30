package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

// List endpoint là call site thật duy nhất của core.Service.List và
// sqlcgen.ListUsers. Không có nó thì List trong interface Store là code chết.

func TestListUsersEmpty(t *testing.T) {
	t.Parallel()

	h, _ := newTestServer()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/users", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body=%s", rec.Code, http.StatusOK, rec.Body)
	}
	var got struct {
		Users []map[string]any `json:"users"`
		Count int              `json:"count"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode %q: %v", rec.Body, err)
	}
	// Phải ra [] chứ không phải null: người gọi API không phải đi đoán.
	if got.Users == nil {
		t.Error("users = null, muốn mảng rỗng []")
	}
	if got.Count != 0 {
		t.Errorf("count = %d, want 0", got.Count)
	}
}

func TestListUsersReturnsSeededRows(t *testing.T) {
	t.Parallel()

	h, svc := newTestServer()
	for _, e := range []string{"1@x.co", "2@x.co", "3@x.co"} {
		if _, err := svc.Create(t.Context(), e, "n"); err != nil {
			t.Fatal(err)
		}
	}

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/users?limit=2&offset=1", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body=%s", rec.Code, rec.Body)
	}
	var got struct {
		Users []map[string]any `json:"users"`
		Count int              `json:"count"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Count != 2 || len(got.Users) != 2 {
		t.Fatalf("count = %d len = %d, want 2", got.Count, len(got.Users))
	}
	if _, ok := got.Users[0]["created_at"]; !ok {
		t.Error("thiếu created_at trong DTO")
	}
}

// limit/offset rác phải bị chặn, không rơi xuống DB.
func TestListUsersBadQuery(t *testing.T) {
	t.Parallel()

	h, _ := newTestServer()
	for _, q := range []string{
		"/v1/users?limit=abc",
		"/v1/users?limit=0",
		"/v1/users?limit=9999",
		"/v1/users?offset=-1",
	} {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, q, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("GET %s => %d, want 400 (body=%s)", q, rec.Code, rec.Body)
		}
	}
}

// Trùng email phải trả 409 Conflict, không phải 500.
func TestCreateUserDuplicate(t *testing.T) {
	t.Parallel()

	h, svc := newTestServer()
	if _, err := svc.Create(t.Context(), "dup@x.co", "A"); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/users",
		strings.NewReader(`{"email":"DUP@x.co","name":"B"}`))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409, body=%s", rec.Code, rec.Body)
	}
}

func BenchmarkListUsers(b *testing.B) {
	h, svc := newTestServer()
	for i := range 100 {
		if _, err := svc.Create(b.Context(), "u"+strconv.Itoa(i)+"@x.co", "n"); err != nil {
			b.Fatal(err)
		}
	}
	req := httptest.NewRequestWithContext(b.Context(), http.MethodGet, "/v1/users?limit=50", nil)

	b.ReportAllocs()
	for b.Loop() {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			b.Fatalf("status = %d", rec.Code)
		}
	}
}
