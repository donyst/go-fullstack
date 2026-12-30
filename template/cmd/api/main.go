// Command api chạy HTTP API.
// main.go chỉ làm 3 việc: đọc config, dựng dependency, chạy server. Nghiệp vụ nằm ở internal/.
package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net"
	"net/http"
	_ "net/http/pprof" //nolint:gosec // G108: mux này chỉ listen trên localhost:6060, khong ra internet
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/example/go-fullstack-template/internal/core"
	"github.com/example/go-fullstack-template/internal/httpapi"
	"github.com/example/go-fullstack-template/internal/store"
)

func main() {
	var (
		addr      = flag.String("addr", ":8080", "địa chỉ listen")
		pprofAddr = flag.String("pprof", "localhost:6060", "địa chỉ pprof, chỉ nên bind localhost")
	)
	flag.Parse()

	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	if err := run(log, *addr, *pprofAddr); err != nil {
		log.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger, addr, pprofAddr string) error {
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

	st := store.NewMemory()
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
