package factoryota

import (
	"io"
	"net"
	"strings"
	"testing"
	"time"
)

type pipeListener struct {
	ch     chan net.Conn
	closed chan struct{}
}

func newPipeListener() *pipeListener {
	return &pipeListener{
		ch:     make(chan net.Conn),
		closed: make(chan struct{}),
	}
}

func (l *pipeListener) Accept() (net.Conn, error) {
	select {
	case c := <-l.ch:
		return c, nil
	case <-l.closed:
		return nil, net.ErrClosed
	}
}

func (l *pipeListener) Close() error {
	select {
	case <-l.closed:
	default:
		close(l.closed)
	}
	return nil
}

func (l *pipeListener) Addr() net.Addr { return &net.TCPAddr{} }

func (l *pipeListener) roundTrip(t *testing.T, req string) string {
	t.Helper()
	client, server := net.Pipe()
	l.ch <- server

	go func() {
		_, _ = client.Write([]byte(req))
	}()

	b, err := io.ReadAll(client)
	_ = client.Close()
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	return string(b)
}

func TestServerRoutesAndReboot(t *testing.T) {
	ln := newPipeListener()
	defer ln.Close()

	beforeCalled := false
	rebooted := make(chan struct{})

	srv := &Server{
		RebootDelay:  10 * time.Millisecond,
		BeforeReboot: func() { beforeCalled = true },
		rebootFunc:   func() { close(rebooted) },
	}
	go func() { _ = srv.Serve(ln) }()

	resp := ln.roundTrip(t, "GET / HTTP/1.1\r\nHost: esp\r\n\r\n")
	if !strings.HasPrefix(resp, "HTTP/1.1 200 OK\r\n") {
		t.Fatalf("GET /: unexpected response: %q", resp)
	}

	resp = ln.roundTrip(t, "GET /factory HTTP/1.1\r\nHost: esp\r\n\r\n")
	if !strings.HasPrefix(resp, "HTTP/1.1 405 Method Not Allowed\r\n") {
		t.Fatalf("GET /factory: unexpected response: %q", resp)
	}

	resp = ln.roundTrip(t, "GET /other HTTP/1.1\r\nHost: esp\r\n\r\n")
	if !strings.HasPrefix(resp, "HTTP/1.1 404 Not Found\r\n") {
		t.Fatalf("GET /other: unexpected response: %q", resp)
	}

	resp = ln.roundTrip(t, "POST /factory HTTP/1.1\r\nHost: esp\r\nContent-Length: 0\r\n\r\n")
	if !strings.HasPrefix(resp, "HTTP/1.1 200 OK\r\n") {
		t.Fatalf("POST /factory: unexpected response: %q", resp)
	}

	select {
	case <-rebooted:
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for reboot trigger")
	}
	if !beforeCalled {
		t.Fatal("expected BeforeReboot to be called")
	}
}
