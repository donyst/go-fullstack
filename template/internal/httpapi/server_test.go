package httpapi

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/example/go-fullstack-template/internal/core"
	"github.com/example/go-fullstack-template/internal/store"
)

func newTestServer() (http.Handler, *core.Service) {
	svc := core.NewService(store.NewMemory())
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	return NewServer(svc, log).Routes(), svc
}

func TestCreateUserOK(t *testing.T) {
	t.Parallel()

	h, _ := newTestServer()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/users",
		strings.NewReader(`{"email":"Bob@X.com","name":"Bob"}`))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d, body = %s", rec.Code, http.StatusCreated, rec.Body)
	}
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode body %q: %v", rec.Body, err)
	}
	if got["email"] != "bob@x.com" {
		t.Errorf("email = %v, want bob@x.com", got["email"])
	}
	if got["id"] == "" || got["id"] == nil {
		t.Error("thiếu id trong response")
	}
}

func TestCreateUserInvalidEmail(t *testing.T) {
	t.Parallel()

	h, _ := newTestServer()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/users", strings.NewReader(`{"email":"nope","name":"B"}`))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnprocessableEntity)
	}
}

// HTTP method phải được enforce bởi mux; POST vào route GET phải trả 405.
func TestMethodNotAllowed(t *testing.T) {
	t.Parallel()

	h, svc := newTestServer()
	u, err := svc.Create(context.Background(), "a@b.co", "A")
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/users/"+u.ID.String(), nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}

func TestGetUserNotFound(t *testing.T) {
	t.Parallel()

	h, _ := newTestServer()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/users/khong-co", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestHealthz(t *testing.T) {
	t.Parallel()

	h, _ := newTestServer()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestRecoverFromPanic(t *testing.T) {
	t.Parallel()

	svc := core.NewService(store.NewMemory())
	// Handler cố tình panic để chứng minh middleware recover đổi thành 500, server không chết.
	h := NewServer(svc, slog.New(slog.NewTextHandler(io.Discard, nil))).
		withRecover(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			panic("boom")
		}))

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/boom", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
}

// BenchmarkServeHTTP đo đường ĐỌC: GET một user đã tồn tại. Đây là thao tác idempotent
// nên lặp lại bao nhiêu vòng cũng cho cùng một kết quả — điều kiện tiền đề của benchmark.
func BenchmarkServeHTTP(b *testing.B) {
	h, svc := newTestServer()
	u, err := svc.Create(context.Background(), "bench@x.com", "B")
	if err != nil {
		b.Fatal(err)
	}
	path := "/v1/users/" + u.ID.String()

	b.ReportAllocs()
	for b.Loop() {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequestWithContext(b.Context(), http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			b.Fatalf("status = %d", rec.Code)
		}
	}
}

// BenchmarkServeHTTPCreate đo đường GHI. POST không idempotent: mỗi vòng phải là email
// khác, nếu lặp lại một email thì từ vòng 2 mọi request đều trả 409 và cái đang đo
// là nhánh xung đột chứ không phải nhánh tạo user.
//
// Đây chính xác là lỗi đã xảy ra với bản trước của benchmark này: nó POST cứng
// "n@x.com" mỗi vòng, xanh khi chạy ít vòng nhưng FAIL ở benchtime mặc định vì
// vòng thứ hai đã trả 409. Bài học: trước khi tin một benchmark lặp lại, hỏi
// "vòng thứ 1000 có đang đo cùng việc với vòng thứ nhất không?"
//
// Hệ quả phải chấp nhận: store phình theo số vòng, nên con số này bao gồm cả chi phí
// map lớn dần — đo throughput khởi tạo, không đo latency ổn định.
func BenchmarkServeHTTPCreate(b *testing.B) {
	h, _ := newTestServer()
	// Benchmark chạy từng vòng một nên biến đếm thường là đủ, không cần atomic.
	var n uint64

	b.ReportAllocs()
	for b.Loop() {
		n++
		body := `{"email":"bench-` + strconv.FormatUint(n, 10) + `@x.co","name":"N"}`
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequestWithContext(b.Context(), http.MethodPost, "/v1/users", strings.NewReader(body)))
		if rec.Code != http.StatusCreated {
			b.Fatalf("status = %d, muốn 201", rec.Code)
		}
	}
}
