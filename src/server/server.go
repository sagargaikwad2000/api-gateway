package server

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"
)

// Server represents the server for the API gateway.
//
// Fields:
//   - addr: address of the server
//   - mux: multiplexer for the server
//   - server: http server for the API gateway
type Server struct {
	addr   string
	mux    *http.ServeMux
	server *http.Server
}

// NewServer creates a new server.
//
// Parameters:
//   - addr: address of the server
//
// Returns:
//   - server: new server
//
// Example:
//
//	server := NewServer(":8080")
//	return server, nil
func NewServer(addr string) *Server {
	mux := http.NewServeMux()
	return &Server{
		addr: addr,
		mux:  mux,
		server: &http.Server{
			Addr:    addr,
			Handler: mux,
		},
	}
}

// Start starts the server.
//
// Parameters:
//   - none
//
// Returns:
//   - nil: if server started successfully
//   - error: if server failed to start
//
// Example:
//
//	err := server.Start()
//	if err != nil {
//		log.Fatalf("start server: %v", err)
//	}
func (s *Server) Start() error {
	log.Println("Starting server on", s.addr)
	err := s.server.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

// Stop stops the server.
//
// Parameters:
//   - none
//
// Returns:
//   - nil: if server stopped successfully
//   - error: if server failed to stop
//
// Example:
//
//	err := server.Stop()
//	if err != nil {
//		log.Fatalf("stop server: %v", err)
//	}
//	return nil
func (s *Server) Stop() error {
	log.Println("Stopping server")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return s.server.Shutdown(ctx)
}

// AddRoute adds a new route to the server.
//
// Parameters:
//   - path: path of the route
//   - handler: handler for the route
//
// Returns:
//   - none
//
// Example:
//
//	server.AddRoute("/api/v1/users", func(w http.ResponseWriter, r *http.Request) {
//		w.WriteHeader(http.StatusOK)
//		w.Write([]byte("Hello, World!"))
//	})
func (s *Server) AddRoute(path string, handler http.HandlerFunc) {
	s.mux.HandleFunc(path, handler)
}
