package api

import (
	"net"
	"net/http"

	"github.com/vscarpenter/Signalbox/internal/clock"
)

type Options struct {
	Clock       clock.Clock
	ReportPanic func(PanicReport)
}

type Server struct {
	options  Options
	http     *http.Server
	listener net.Listener
}

func New(options Options) *Server {
	s := newServer(options)
	s.install(routes())
	return s
}

func newServer(options Options) *Server {
	return &Server{options: options, http: &http.Server{}}
}

func (s *Server) install(table []route) {
	s.http.Handler = s.recoverPanics(newRouter(table))
}
