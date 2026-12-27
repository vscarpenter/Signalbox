package api

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"sync"
)

// ErrNotLoopback is the error for an address that other machines could reach, or
// that a name server could change.
var ErrNotLoopback = errors.New("not a literal loopback IP address with a port")

// Listen opens the port of address, which is a literal loopback IP address with
// a port, and returns the address it got. Port 0 picks a free port. A port that
// is taken is the error of the system as it is. No other port is tried, because
// the clients would keep talking to the program that took it.
func (s *Server) Listen(address string) (net.Addr, error) {
	parsed, err := netip.ParseAddrPort(address)
	if err != nil || !parsed.Addr().IsLoopback() {
		return nil, fmt.Errorf("api: listen on %q: %w", address, ErrNotLoopback)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopping.Load() {
		return nil, http.ErrServerClosed
	}
	if s.listener != nil {
		return nil, errors.New("api: the server listens already")
	}
	listener, err := net.Listen("tcp", parsed.String())
	if err != nil {
		return nil, err
	}
	s.listener = onceListener{listener, sync.OnceValue(listener.Close)}
	s.hosts = loopbackHosts(strconv.Itoa(listener.Addr().(*net.TCPAddr).Port))
	return listener.Addr(), nil
}

// onceListener closes once. Shutdown and net/http both close it, and the error
// of a second close would become the result of Shutdown.
type onceListener struct {
	net.Listener
	close func() error
}

func (l onceListener) Close() error { return l.close() }

// Serve answers requests until Shutdown begins, and then returns nil. That is
// before the requests in flight are done, so wait for Shutdown to return.
func (s *Server) Serve() error {
	s.mu.Lock()
	listener := s.listener
	s.mu.Unlock()
	if listener == nil {
		return errors.New("api: Serve needs a Listen before it")
	}
	err := s.http.Serve(listener)
	if s.stopping.Load() {
		return nil
	}
	return err
}

func (s *Server) closeListener() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.listener == nil {
		return nil
	}
	return s.listener.Close()
}
