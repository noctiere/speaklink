package platform_transport_http_server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	logger "speaklink/internal/platform/logger"
	http_router "speaklink/internal/platform/transport/http/router"

	"go.uber.org/zap"
)

type Server struct {
	cfg Config
	mux *http_router.Mux
	log *logger.Logger
}

func NewServer(cfg Config, mux *http_router.Mux, log *logger.Logger) *Server {
	return &Server{
		cfg: cfg,
		mux: mux,
		log: log,
	}
}

func (s *Server) Run(ctx context.Context) error {
	server := &http.Server{
		Addr:    s.cfg.Addr,
		Handler: s.mux,
	}

	ch := make(chan error, 1)
	go func() {
		defer close(ch)

		s.log.Warn("Starting HTTP server...", zap.String("addr", s.cfg.Addr))

		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			ch <- err
		}
	}()

	select {
	case err := <-ch:
		if err != nil {
			return fmt.Errorf("listen and serve HTTP: %w", err)
		}
	case <-ctx.Done():
		s.log.Warn("Shutting down HTTP server...")

		shutdownCtx, cancel := context.WithTimeout(context.Background(), s.cfg.ShutdownTimeout)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			_ = server.Close()
			return fmt.Errorf("shutting down HTTP server: %w", err)
		}

		s.log.Warn("HTTP server shutdown complete!")
	}

	return nil
}
