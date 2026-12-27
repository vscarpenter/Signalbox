package api

import (
	"errors"
	"net"
)

var ErrNotLoopback = errors.New("not a literal loopback IP address with a port")

func (s *Server) Listen(address string) (net.Addr, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	s.listener = l
	return l.Addr(), err
}

func (s *Server) Serve() error {
	if s.listener == nil {
		return nil
	}
	return s.http.Serve(s.listener)
}
