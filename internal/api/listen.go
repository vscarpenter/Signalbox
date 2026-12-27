package api

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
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
	if s.listener != nil {
		return nil, errors.New("api: the server listens already")
	}
	listener, err := net.Listen("tcp", parsed.String())
	if err != nil {
		return nil, err
	}
	s.listener = listener
	return listener.Addr(), nil
}

// Serve answers requests until the listener ends, and returns why it ended.
func (s *Server) Serve() error {
	s.mu.Lock()
	listener := s.listener
	s.mu.Unlock()
	if listener == nil {
		return errors.New("api: Serve needs a Listen before it")
	}
	return s.http.Serve(listener)
}
