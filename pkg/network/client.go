package network

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Client struct {
	id      string
	uuid    string
	conn    Conn
	timeout time.Duration

	cancel context.CancelFunc
	done   chan struct{}
}

type ClientOption func(*Client)

func WithClientTimeout(timeout time.Duration) ClientOption {
	return func(client *Client) {
		client.timeout = timeout
	}
}

func NewClient(id string, conn Conn, opts ...ClientOption) *Client {
	c := &Client{
		id:      id,
		uuid:    uuid.New().String(),
		timeout: time.Minute,
		conn:    conn,
		done:    make(chan struct{}),
		cancel:  func() {},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

func (c *Client) Serve(ctx context.Context, h func(ctx context.Context, c *Client, data []byte) error) error {
	ctx, c.cancel = context.WithCancel(ctx)
	defer c.conn.Close()
	ch := make(chan error, 2)
	go c.watch(ctx, ch, h)
	go c.ping(ctx, ch)
	return <-ch
}
func (c *Client) ID() string   { return c.id }
func (c *Client) UUID() string { return c.uuid }

func (c *Client) Close() error {
	close(c.done)
	c.cancel()
	return nil
}

func (c *Client) watch(ctx context.Context, ech chan<- error, h func(ctx context.Context, c *Client, data []byte) error) {
	for {
		select {
		case <-ctx.Done():
			ech <- ctx.Err()
			return
		default:
			data, err := c.conn.Read(ctx)
			if err != nil {
				ech <- err
				return
			}
			if err = h(ctx, c, data); err != nil {
				ech <- err
				return
			}
		}
	}
}

func (c *Client) Write(ctx context.Context, data []byte) error {
	return c.conn.Write(ctx, data)
}

func (c *Client) ping(ctx context.Context, ech chan<- error) {
	for {
		select {
		case <-ctx.Done():
			ech <- ctx.Err()
			return
		case <-time.After(c.timeout):
			if err := c.conn.Ping(ctx); err != nil {
				ech <- err
				return
			}
		}
	}
}

func (c *Client) Done() <-chan struct{} { return c.done }
