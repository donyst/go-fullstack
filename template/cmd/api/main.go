// Command api chạy HTTP API.
// main.go chỉ làm 3 việc: đọc config, dựng dependency, chạy server. Nghiệp vụ nằm ở internal/.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	_ "net/http/pprof" //nolint:gosec // G108: mux này chỉ listen trên localhost:6060, không ra internet
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/example/go-fullstack-template/internal/core"
	"github.com/example/go-fullstack-template/internal/httpapi"
	"github.com/example/go-fullstack-template/internal/store"
)

// openStore chọn backend theo DSN. Trả về một hàm đóng để caller defer; store
// không sở hữu vòng đời kết nối bên trong business logic.
func openStore(log *slog.Logger, dsn string) (core.Store, func(), error) {
	if dsn == "" {
		log.Info("store: in-memory (chưa đặt -dsn)")
		return store.NewMemory(), func() {}, nil
	}

	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, nil, fmt.Errorf("phân tích DSN: %w", err)
	}
	// CreatePool phải chạy với ctx có deadline: nếu Postgres chưa lên, nó sẽ chờ
	// connect vô hạn và service treo ngay lúc khởi động.
	initCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(initCtx, cfg)
	if err != nil {
		return nil, nil, fmt.Errorf("tạo pgx pool: %w", err)
	}
	if err := pool.Ping(initCtx); err != nil {
		pool.Close()
		return nil, nil, fmt.Errorf("ping postgres %s: %w", redactDSN(dsn), err)
	}
	log.Info("store: postgres", "host", cfg.ConnConfig.Host, "database", cfg.ConnConfig.Database)
	return store.NewPostgres(pool), pool.Close, nil
}

// redactDSN bỏ mật khẩu khỏi DSN trước khi ghi ra log. Mật khẩu trong URL là
// thông tin nhạy cảm, không được xuất hiện ở dòng khởi động.
func redactDSN(dsn string) string {
	u, err := url.Parse(dsn)
	if err != nil || u.User == nil {
		return "<dsn không hợp lệ>"
	}
	if _, hasPw := u.User.Password(); hasPw {
		u.User = url.User(u.User.Username())
	}
	return u.String()
}

func main() {
	var (
		addr      = flag.String("addr", ":8080", "địa chỉ listen")
		pprofAddr = flag.String("pprof", "localhost:6060", "địa chỉ pprof, chỉ nên bind localhost")
		// dsn rỗng = dùng in-memory store, chạy được ngay không cần Postgres.
		// Có DSN = dùng pgx + sqlc. Đây là DUY NHẤT chỗ phải đổi để chuyển backend.
		dsn = flag.String("dsn", "", "Postgres DSN, ví dụ postgres://user:pass@localhost:5432/db?sslmode=disable. Để trống dùng in-memory")
	)
	flag.Parse()

	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	if err := run(log, *addr, *pprofAddr, *dsn); err != nil {
		log.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger, addr, pprofAddr, dsn string) error {
	// ctx gốc huỷ khi nhận Ctrl+C / SIGTERM -> mọi work đang chạy nhận được tín hiệu.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// pprof trên cổng riêng, bind loopback. Đừng bao giờ mở ra internet.
	pprofSrv := &http.Server{Addr: pprofAddr, Handler: nil, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		if err := pprofSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Debug("pprof server stopped", "err", err)
		}
	}()

	st, closeStore, err := openStore(log, dsn)
	if err != nil {
		return err
	}
	defer closeStore()

	svc := core.NewService(st)
	api := httpapi.NewServer(svc, log)

	srv := &http.Server{
		Addr:              addr,
		Handler:           api.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
		BaseContext: func(net.Listener) context.Context {
			return ctx
		},
	}

	errc := make(chan error, 1)
	go func() {
		log.Info("listening", "addr", addr, "pprof", pprofAddr)
		errc <- srv.ListenAndServe()
	}()

	select {
	case err := <-errc:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	case <-ctx.Done():
		log.Info("shutting down")
	}

	// Shutdown tách riêng ctx: ctx gốc đã huỷ rồi, dùng nó thì graceful shutdown chết ngay.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("graceful shutdown thất bại", "err", err)
	}
	_ = pprofSrv.Shutdown(shutdownCtx)
	return nil
}
