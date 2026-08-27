package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"ventpulse/internal/application"
	"ventpulse/internal/clock"
	"ventpulse/internal/config"
	"ventpulse/internal/httpapi"
	"ventpulse/internal/store"
)

func main() {
	l := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	c, e := config.Load()
	if e != nil {
		l.Error("配置失败", "错误", e)
		os.Exit(1)
	}
	repo, e := store.OpenJSON(c.DataPath)
	if e != nil {
		l.Error("仓储失败", "错误", e)
		os.Exit(1)
	}
	defer repo.Close()
	service := application.New(repo, clock.System{})
	server := &http.Server{Addr: c.Address, Handler: httpapi.New(service, l), ReadHeaderTimeout: 5 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	errc := make(chan error, 1)
	go func() { l.Info("风脉已启动", "地址", c.Address); errc <- server.ListenAndServe() }()
	select {
	case <-ctx.Done():
	case e := <-errc:
		if !errors.Is(e, http.ErrServerClosed) {
			os.Exit(1)
		}
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	server.Shutdown(shutdown)
}
