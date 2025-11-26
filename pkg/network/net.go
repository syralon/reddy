package network

import (
	"context"
	"encoding/binary"
	"net"
	"time"
)

type netConn struct {
	net.Conn
	timeout time.Duration
}

func FromNetConn(conn net.Conn, timeout time.Duration) Conn {
	return &netConn{Conn: conn, timeout: timeout}
}

func (c *netConn) Read(ctx context.Context) ([]byte, error) {
	deadline, ok := ctx.Deadline()
	if !ok {
		deadline = time.Now().Add(c.timeout)
	}
	_ = c.SetReadDeadline(deadline)
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
			pk, err := readPacket(c.Conn)
			if err != nil {
				return nil, err
			}
			_ = c.SetReadDeadline(time.Now().Add(c.timeout))
			if pk.Ping {
				continue
			}
			return pk.Body, nil
		}
	}
}

func (c *netConn) Write(_ context.Context, data []byte) error {
	p := &packet{Ping: false, Body: data}
	_, err := p.Write(c.Conn)
	return err
}

func (c *netConn) Ping(_ context.Context) error {
	data := make([]byte, 8)
	binary.BigEndian.PutUint64(data, uint64(time.Now().UnixMilli()))
	p := &packet{Ping: true, Body: data}
	_, err := p.Write(c.Conn)
	return err
}
