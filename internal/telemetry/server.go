package telemetry

import "context"

// Server exposes Prometheus metrics.
type Server struct{}

func NewServer() *Server {
	return &Server{}
}

func (s *Server) Run(ctx context.Context) error {
	<-ctx.Done()
	return ctx.Err()
}
