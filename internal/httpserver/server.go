package httpserver

import (
	"context"
	"errors"
	"log"
	"net/http"
	"sync"
	"time"
)

const shutdownTimeout = 10 * time.Second

type Server struct {
	httpServer *http.Server

	mu     sync.Mutex
	active *activeRender
}

type activeRender struct {
	cancel context.CancelFunc
}

func New(addr string) *Server {
	server := &Server{}

	server.httpServer = &http.Server{
		Addr:              addr,
		Handler:           newRouter(server),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	return server
}

// Cancela o render anterior antes de registrar o novo, garantindo que apenas o
// render mais recente continue consumindo CPU. O release devolvido so limpa o
// slot se ele ainda pertencer a este render.
func (s *Server) supersedeActiveRender(parent context.Context) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(parent)
	current := &activeRender{cancel: cancel}

	s.mu.Lock()
	previous := s.active
	s.active = current
	s.mu.Unlock()

	if previous != nil {
		previous.cancel()
	}

	return ctx, func() {
		cancel()

		s.mu.Lock()
		if s.active == current {
			s.active = nil
		}
		s.mu.Unlock()
	}
}

func (s *Server) Addr() string {
	return s.httpServer.Addr
}

func (s *Server) Run(ctx context.Context) error {
	errCh := make(chan error, 1)

	go func() {
		if err := s.httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
			return
		}
		errCh <- nil
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		log.Println("shutting down server")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		return s.httpServer.Shutdown(shutdownCtx)
	}
}
