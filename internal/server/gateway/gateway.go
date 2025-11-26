package gateway

import (
	"context"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/syralon/reddy/internal/config"
	"github.com/syralon/reddy/internal/service/authorize"
	"github.com/syralon/reddy/pkg/router"
	authorizepb "github.com/syralon/reddy/proto/reddy/authorize"
	"net/http"
)

type Server struct {
	srv *http.Server
}

func (s *Server) Serve(_ context.Context) error      { return s.srv.ListenAndServe() }
func (s *Server) Shutdown(ctx context.Context) error { return s.srv.Shutdown(ctx) }

func NewServer(c *config.Config, s *authorize.Service) (*Server, error) {
	ctx := context.Background()
	mux := runtime.NewServeMux()
	if err := authorizepb.RegisterAuthorizeServiceHandlerServer(ctx, mux, s); err != nil {
		return nil, err
	}
	r := router.New()
	r.Route("/v1/authorize/callback", s.Callback())
	r.Route("/v1", mux)
	srv := &http.Server{
		Addr:    c.Gateway.Listen,
		Handler: r,
	}
	return &Server{srv: srv}, nil
}
