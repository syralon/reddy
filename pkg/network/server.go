package network

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"time"
)

type Server struct {
	clients  Clients
	listener net.Listener
	endpoint string

	timeout         time.Duration
	limit           chan struct{}
	enableWebsocket bool
	identity        func(ctx context.Context, conn Conn) (string, error)
	callback        ClientCallback
	handler         ClientHandler

	cancel context.CancelFunc
}

type ServerOption func(*Server)

func WithMaxConn(max int) ServerOption {
	return func(s *Server) {
		s.limit = make(chan struct{}, max)
	}
}

func WithIdentity(identity func(ctx context.Context, conn Conn) (string, error)) ServerOption {
	return func(s *Server) {
		s.identity = identity
	}
}

func WithTimeout(timeout time.Duration) ServerOption {
	return func(s *Server) {
		if timeout > 0 {
			s.timeout = timeout
		}
	}
}

func WithEnableWebsocket(enable bool) ServerOption {
	return func(s *Server) {
		s.enableWebsocket = enable
	}
}

func WithEndpoint(endpoint string) ServerOption {
	return func(s *Server) {
		s.endpoint = endpoint
	}
}

func WithRemoteServer(resolver RemoteClientResolver, registry RemoteClientRegistry, dialer RemoteClientDialer) ServerOption {
	return func(s *Server) {
		s.clients.RemoteClients = &RemoteClients{
			Resolver: resolver,
			Registry: registry,
			Dialer:   dialer,
		}
	}
}

func WithClientCallback(callback ClientCallback) ServerOption {
	return func(s *Server) {
		s.callback = callback
	}
}

func WithClientHandler(handler ClientHandler) ServerOption {
	return func(s *Server) {
		s.handler = handler
	}
}

func NewServer(listener net.Listener, options ...ServerOption) *Server {
	srv := &Server{
		listener: listener,
		timeout:  time.Minute,
		cancel:   func() {},
	}
	for _, opt := range options {
		opt(srv)
	}
	if srv.limit == nil {
		srv.limit = make(chan struct{}, 1024)
	}
	if srv.identity == nil {
		srv.identity = func(ctx context.Context, conn Conn) (string, error) {
			return conn.RemoteAddr().String(), nil
		}
	}
	if srv.callback == nil {
		srv.callback = &NoneCallback{}
	}
	if srv.handler == nil {
		srv.handler = &EchoClientHandler{}
	}
	return srv
}

func (s *Server) WriteTo(ctx context.Context, to []string, data []byte) error {
	return s.clients.WriteTo(ctx, to, data)
}

func (s *Server) Serve(ctx context.Context) error {
	ctx, s.cancel = context.WithCancel(ctx)
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			return err
		}
		var cc Conn
		if s.enableWebsocket {
			cc, err = NewSocketConn(conn, s.timeout)
			if err != nil {
				_ = conn.Close()
				continue
			}
		} else {
			cc = FromNetConn(conn, s.timeout)
		}
		go s.handle(ctx, cc)
	}
}

func (s *Server) handle(ctx context.Context, conn Conn) {
	defer func() { <-s.limit }()

	select {
	case <-ctx.Done():
		_ = conn.Close()
		return
	case s.limit <- struct{}{}:
	}

	id, err := s.identity(ctx, conn)
	if err != nil {
		_ = conn.Close()
		return
	}

	client, err := s.clients.New(ctx, id, s.endpoint, conn, WithClientTimeout(s.timeout))
	if err != nil {
		_ = conn.Close()
		return
	}
	defer func() { _ = s.clients.Remove(ctx, id, client.uuid) }()
	s.callback.OnConnected(ctx, client)
	defer s.callback.OnDisconnected(ctx, client)
	err = client.Serve(ctx, func(ctx context.Context, c *Client, data []byte) error {
		return s.handler.Handle(ctx, s, c, data)
	})
	if err != nil {
		slog.ErrorContext(ctx, err.Error(), "id", id)
	}
}

func (s *Server) Shutdown(_ context.Context) error {
	s.cancel()
	return errors.Join(
		s.clients.Close(),
		s.clients.WaitWithTimeout(context.Background(), 15*time.Second),
		s.listener.Close(),
	)
}
