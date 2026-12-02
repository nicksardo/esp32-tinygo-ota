// Package factoryota provides the minimal runtime support needed for a TinyGo
// (or Go) application running in an ESP32 OTA slot to reboot into the 'factory'
// OTA updater partition via a lightweight HTTP server.
//
// It intentionally depends only on the Go standard library (plus TinyGo's
// runtime/volatile on ESP32 targets) so it stays tiny on microcontrollers.
package factoryota

import (
	"net"
	"strings"
	"time"
)

const (
	// RTCFlagAddr is the RTC/LP SRAM address read by the custom second-stage
	// bootloader on ESP32, ESP32-S2, ESP32-S3, ESP32-C3, and ESP32-C6.
	RTCFlagAddr uintptr = 0x50001FF0

	// RTCMagic ("OTA1") signals the bootloader to perform a one-shot boot into
	// the 'factory' partition.
	RTCMagic uint32 = 0x4F544131

	// DefaultPath is the HTTP POST path that triggers a reboot to factory mode.
	DefaultPath = "/factory"

	// DefaultRebootDelay gives the TCP stack time to flush the HTTP 200 response
	// before resetting the chip.
	DefaultRebootDelay = 250 * time.Millisecond
)

// RebootToFactory writes RTCMagic to RTCFlagAddr and performs a hardware
// software reset so the custom bootloader boots into the 'factory' partition.
//
// On ESP32 hardware this function does not return.
func RebootToFactory() {
	rebootToFactory()
}

// Server is a minimal HTTP/1.1 server built directly on net.Listener (avoiding
// net/http overhead in TinyGo) that exposes a POST endpoint to trigger factory
// OTA mode.
type Server struct {
	// Path is the POST route that triggers RebootToFactory. Defaults to DefaultPath.
	Path string

	// RebootDelay is how long to wait after sending the HTTP response before
	// resetting the chip. Defaults to DefaultRebootDelay.
	RebootDelay time.Duration

	// BeforeReboot, if non-nil, is called right before RebootToFactory.
	BeforeReboot func()

	// rebootFunc overrides RebootToFactory in unit tests when non-nil.
	rebootFunc func()
}

// ListenAndServe listens on the TCP address addr (e.g. ":80") and serves the
// factory-mode trigger endpoint until the listener fails or the chip reboots.
func ListenAndServe(addr string) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	defer ln.Close()
	return (&Server{}).Serve(ln)
}

// Serve accepts incoming TCP connections on ln and handles minimal HTTP/1.1
// requests sequentially using a fixed stack buffer.
func (s *Server) Serve(ln net.Listener) error {
	path := s.Path
	if path == "" {
		path = DefaultPath
	}
	delay := s.RebootDelay
	if delay <= 0 {
		delay = DefaultRebootDelay
	}

	var buf [512]byte
	for {
		conn, err := ln.Accept()
		if err != nil {
			return err
		}

		trigger := s.handleConn(conn, buf[:], path)
		_ = conn.Close()

		if trigger {
			time.Sleep(delay)
			if s.BeforeReboot != nil {
				s.BeforeReboot()
			}
			if s.rebootFunc != nil {
				s.rebootFunc()
				return nil
			}
			RebootToFactory()
		}
	}
}

func (s *Server) handleConn(conn net.Conn, buf []byte, triggerPath string) bool {
	_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))

	n, err := readRequestHead(conn, buf)
	if err != nil || n == 0 {
		return false
	}

	raw := string(buf[:n])
	if nl := strings.IndexByte(raw, '\n'); nl >= 0 {
		raw = raw[:nl]
	}
	line := strings.TrimRight(raw, "\r")
	method, target, ok := parseRequestLine(line)
	if !ok {
		writeResponse(conn, "400 Bad Request", "Bad request\n")
		return false
	}

	// Strip optional query string.
	if q := strings.IndexByte(target, '?'); q >= 0 {
		target = target[:q]
	}

	switch {
	case target == triggerPath && method == "POST":
		writeResponse(conn, "200 OK", "OK - rebooting into factory OTA mode\n")
		return true
	case target == triggerPath:
		writeResponseExtra(conn, "405 Method Not Allowed", "Allow: POST\r\n", "Use POST "+triggerPath+"\n")
		return false
	case target == "/" && method == "GET":
		writeResponse(conn, "200 OK", "OK - POST "+triggerPath+" to enter factory OTA mode\n")
		return false
	default:
		writeResponse(conn, "404 Not Found", "Not found\n")
		return false
	}
}

// readRequestHead reads until the end of the HTTP header block (\r\n\r\n) or
// until buf is full so closing the socket won't RST unread header bytes.
func readRequestHead(conn net.Conn, buf []byte) (int, error) {
	total := 0
	for total < len(buf) {
		n, err := conn.Read(buf[total:])
		if n > 0 {
			total += n
			if total >= 4 && hasHeaderEnd(buf[:total]) {
				return total, nil
			}
		}
		if err != nil {
			return total, err
		}
	}
	return total, nil
}

func hasHeaderEnd(b []byte) bool {
	for i := 3; i < len(b); i++ {
		if b[i-3] == '\r' && b[i-2] == '\n' && b[i-1] == '\r' && b[i] == '\n' {
			return true
		}
	}
	return false
}

func parseRequestLine(line string) (method, target string, ok bool) {
	sp1 := strings.IndexByte(line, ' ')
	if sp1 <= 0 {
		return "", "", false
	}
	rest := line[sp1+1:]
	sp2 := strings.IndexByte(rest, ' ')
	if sp2 <= 0 {
		return "", "", false
	}
	return line[:sp1], rest[:sp2], true
}

func writeResponse(conn net.Conn, status, body string) {
	writeResponseExtra(conn, status, "", body)
}

func writeResponseExtra(conn net.Conn, status, extraHeaders, body string) {
	resp := "HTTP/1.1 " + status + "\r\n" +
		"Content-Type: text/plain\r\n" +
		"Content-Length: " + itoa(len(body)) + "\r\n" +
		extraHeaders +
		"Connection: close\r\n\r\n" +
		body
	_, _ = conn.Write([]byte(resp))
}

// itoa avoids pulling in strconv/fmt for a single non-negative integer.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var digits [20]byte
	i := len(digits)
	for n > 0 {
		i--
		digits[i] = byte('0' + n%10)
		n /= 10
	}
	return string(digits[i:])
}
