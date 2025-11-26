package network

import (
	"context"
	"net"
	"net/http"
	"testing"
	"time"

	gws "github.com/gorilla/websocket"
	"github.com/stretchr/testify/suite"
	"golang.org/x/net/websocket"
)

type SocketConnSuite struct {
	suite.Suite

	addr string

	wsChan  chan []byte
	tcpChan chan []byte
}

func (s *SocketConnSuite) SetupSuite() {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	s.NoError(err)
	s.wsChan = make(chan []byte, 1)
	s.tcpChan = make(chan []byte, 1)
	s.addr = ln.Addr().String()
	ch := make(chan error, 1)

	upgrader := &gws.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}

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
			go s.onConnect(conn, upgrader)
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

func (s *SocketConnSuite) onConnect(conn net.Conn, upgrader *gws.Upgrader) {
	cc, err := FromSocketConn(conn, time.Minute, WithSocketUpgrader(upgrader))
	s.NoError(err)
	ctx := context.Background()
	for {
		data, err := cc.Read(ctx)
		if err != nil {
			s.T().Error(err)
			return
		}
		s.T().Log(string(data))
		s.wsChan <- data
		s.tcpChan <- data
	}
}

func (s *SocketConnSuite) TestWebsocket() {
	local, err := net.Listen("tcp", "127.0.0.1:0")
	s.NoError(err)
	addr := local.Addr().String()
	_ = local.Close()
	conn, err := websocket.Dial("ws://"+s.addr, "", "htt://"+addr)
	s.NoError(err)

	data := []byte("hello world")
	if err = websocket.Message.Send(conn, data); err != nil {
		s.T().Error(err)
	}
	select {
	case <-time.After(5 * time.Second):
		s.T().Error("timeout")
	case val := <-s.wsChan:
		s.Equal(data, val)
	}
}

func (s *SocketConnSuite) TestTCP() {
	conn, err := net.Dial("tcp", s.addr)
	s.NoError(err)
	cc := FromNetConn(conn, time.Minute)
	data := []byte("hello world")
	err = cc.Write(context.Background(), data)
	s.NoError(err)
	select {
	case <-time.After(5 * time.Second):
		s.T().Error("timeout")
	case val := <-s.tcpChan:
		s.Equal(data, val)
	}
}

func TestSocketConn(t *testing.T) {
	suite.Run(t, new(SocketConnSuite))
}
