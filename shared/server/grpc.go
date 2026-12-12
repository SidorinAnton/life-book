package server

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"time"

	"google.golang.org/grpc"
)

// Запускает gRPC-сервер на указанном адресе и корректно останавливает его при отмене контекста
func RunGRPC(ctx context.Context, srv *grpc.Server, addr string, log *slog.Logger, shutdownTimeout time.Duration) error {
	if shutdownTimeout <= 0 {
		shutdownTimeout = 5 * time.Second
	}

	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen grpc %s: %w", addr, err)
	}

	errCh := make(chan error, 1)

	go func() {
		log.InfoContext(ctx, "starting grpc server", "addr", addr)
		if err := srv.Serve(lis); err != nil {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		if err != nil {
			return fmt.Errorf("serve grpc: %w", err)
		}
		return nil
	case <-ctx.Done():
		// В реальности для lifecycle-событий (старт/остановка сервера) используют отдельный
		// фоновый контекст или методы без *Context, потому что исходный ctx уже отменён
		// сигналом завершения (SIGINT/SIGTERM) и не относится к конкретному запросу.
		log.Info("shutting down grpc server", "addr", addr)

		// GracefulStop ждёт завершения активных RPC-вызовов, но не ждёт вечно,
		// поэтому ставим таймер на принудительный Stop().
		stopped := make(chan struct{})
		go func() {
			srv.GracefulStop()
			close(stopped)
		}()

		timer := time.NewTimer(shutdownTimeout)
		defer timer.Stop()

		select {
		case <-stopped:
			return nil
		case <-timer.C:
			log.Warn("grpc graceful shutdown timed out, forcing stop", "addr", addr)
			srv.Stop()
			return nil
		}
	}
}
