package network

import "context"

type ClientCallback interface {
	OnConnected(ctx context.Context, c *Client)
	OnDisconnected(ctx context.Context, c *Client)
}

type NoneCallback struct{}

func (*NoneCallback) OnConnected(_ context.Context, _ *Client)    {}
func (*NoneCallback) OnDisconnected(_ context.Context, _ *Client) {}

type EchoClientHandler struct{}

func (e *EchoClientHandler) Handle(ctx context.Context, w Writer, c *Client, data []byte) error {
	return c.Write(ctx, data)
}

type ClientHandler interface {
	Handle(ctx context.Context, w Writer, c *Client, data []byte) error
}
