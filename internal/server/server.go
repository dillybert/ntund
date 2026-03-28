package server

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/dillybert/ntund/internal/config"
	"github.com/dillybert/ntund/internal/hub"
)

type Server struct {
	http   *http.Server
	config *config.Config
}

func NewServer(h *hub.Hub, config *config.Config, serverContext context.Context) *Server {
	handler := NewHandler(h, serverContext)

	mux := http.NewServeMux()
	mux.Handle("/room/", handler)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	})

	httpServer := &http.Server{
		Addr:    fmt.Sprintf("%s:%d", config.Host, config.Port),
		Handler: mux,

		ReadHeaderTimeout: time.Second * 5,
		ReadTimeout:       hub.ReadTimeout,
		IdleTimeout:       hub.ReadTimeout * 2,
		WriteTimeout:      0,

		ErrorLog: nil,
	}

	return &Server{
		http:   httpServer,
		config: config,
	}
}

func (s *Server) Start(ctx context.Context) error {
	go func() {
		<-ctx.Done()

		shutdownCtx, cancel := context.WithTimeout(context.Background(), time.Second*15)
		defer cancel()

		slog.Info("shutting down server")

		err := s.http.Shutdown(shutdownCtx)
		if err != nil {
			slog.Error("failed to shutdown server", "error", err)
		}
	}()

	err := s.http.ListenAndServe()
	if err == http.ErrServerClosed {
		return nil
	}

	return fmt.Errorf("failed to start server: %w", err)
}
