package network

import (
	"bufio"
	"context"
	"encoding/binary"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

type SocketOption func(conn *socketConn)

func WithSocketUpgrader(upgrader *websocket.Upgrader) SocketOption {
	return func(conn *socketConn) {
		conn.upgrader = upgrader
	}
}

func WithSocketCheckOrigin(fn func(r *http.Request) bool) SocketOption {
	return func(conn *socketConn) {
		if conn.upgrader == nil {
			conn.upgrader = &websocket.Upgrader{}
		}
		conn.upgrader.CheckOrigin = fn
	}
}

func applySocketOptions(opts ...SocketOption) *socketConn {
	sc := &socketConn{upgrader: &websocket.Upgrader{}}
	for _, opt := range opts {
		opt(sc)
	}
	return sc
}

func NewSocketConn(conn net.Conn, timeout time.Duration, opts ...SocketOption) (Conn, error) {
	br := bufio.NewReader(conn)
	peek, _ := br.Peek(3)
	if len(peek) == 3 && (string(peek) == "GET" || string(peek) == "POS") {
		r, err := http.ReadRequest(br)
		if err != nil {
			_ = conn.Close()
			return nil, err
		}
		sc := applySocketOptions(opts...)
		w := newHijackResponseResponse(conn)
		ws, err := sc.upgrader.Upgrade(w, r, nil)
		if err != nil {
			_ = conn.Close()
			return nil, err
		}
		sc.Conn = ws
		if timeout == 0 {
			timeout = time.Minute
		}
		_ = ws.SetReadDeadline(time.Now().Add(timeout))
		ws.SetPongHandler(func(data string) error {
			return ws.SetReadDeadline(time.Now().Add(timeout))
		})
		return sc, nil
	} else {
		return FromNetConn(&peekedConn{Conn: conn, peek: br}, timeout), nil
	}
}

type peekedConn struct {
	net.Conn
	peek *bufio.Reader
}

func (c *peekedConn) Read(p []byte) (int, error) {
	return c.peek.Read(p)
}

type socketConn struct {
	*websocket.Conn

	upgrader *websocket.Upgrader
}

func (sc *socketConn) Read(_ context.Context) ([]byte, error) {
	_, data, err := sc.Conn.ReadMessage()
	if err != nil {
		return nil, err
	}
	return data, nil
}

func (sc *socketConn) Ping(_ context.Context) error {
	data := make([]byte, 8)
	binary.BigEndian.PutUint64(data, uint64(time.Now().UnixMilli()))
	return sc.Conn.WriteMessage(websocket.PingMessage, data)
}

func (sc *socketConn) Write(_ context.Context, data []byte) error {
	return sc.Conn.WriteMessage(websocket.BinaryMessage, data)
}

type hijackResponse struct {
	conn        net.Conn
	header      http.Header
	statusCode  int
	wroteHeader bool
}

func newHijackResponseResponse(conn net.Conn) *hijackResponse {
	return &hijackResponse{
		conn:       conn,
		header:     make(http.Header),
		statusCode: http.StatusOK,
	}
}

func (w *hijackResponse) Header() http.Header {
	return w.header
}

func (w *hijackResponse) WriteHeader(code int) {
	if w.wroteHeader {
		return
	}
	w.wroteHeader = true
	w.statusCode = code

	statusText := http.StatusText(code)
	_, _ = fmt.Fprintf(w.conn, "HTTP/1.1 %d %s\r\n", code, statusText)
	for k, v := range w.header {
		_, _ = fmt.Fprintf(w.conn, "%s: %s\r\n", k, strings.Join(v, ", "))
	}
	_, _ = fmt.Fprint(w.conn, "\r\n")
}

func (w *hijackResponse) Write(b []byte) (int, error) {
	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}
	return w.conn.Write(b)
}

func (w *hijackResponse) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	return w.conn, bufio.NewReadWriter(bufio.NewReader(w.conn), bufio.NewWriter(w.conn)), nil
}

func WrapSocketConn(conn *websocket.Conn) Conn {
	return &socketConn{Conn: conn}
}
