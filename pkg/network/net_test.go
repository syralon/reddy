package network

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
)

type NetConnSuite struct {
	suite.Suite

	addr string

	ch chan []byte
}

func (s *NetConnSuite) SetupSuite() {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	s.NoError(err)
	s.ch = make(chan []byte, 1)
	s.addr = ln.Addr().String()
	ch := make(chan error, 1)

	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				select {
				case ch <- err:
				default:
				}
				return
			}
			s.onConnect(conn)
		}
	}()

	select {
	case <-time.After(100 * time.Millisecond):
		s.T().Log(s.addr)
		return
	case err = <-ch:
		s.NoError(err)
	}
}

func (s *NetConnSuite) onConnect(conn net.Conn) {
	cc := FromNetConn(conn, 5*time.Second)
	ctx := context.Background()
	for {
		data, err := cc.Read(ctx)
		if err != nil {
			s.T().Error(err)
			return
		}
		s.T().Log(string(data))
		s.ch <- data
	}
}

func (s *NetConnSuite) TestTCP() {
	conn, err := net.Dial("tcp", s.addr)
	s.NoError(err)
	cc := FromNetConn(conn, time.Minute)
	data := []byte("hello world")
	err = cc.Write(context.Background(), data)
	s.NoError(err)
	select {
	case <-time.After(5 * time.Second):
		s.T().Error("timeout")
	case val := <-s.ch:
		s.Equal(data, val)
	}
}

func TestNetConn(t *testing.T) {
	suite.Run(t, new(NetConnSuite))
}
