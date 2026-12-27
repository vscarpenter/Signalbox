// Package api is the HTTP server of the daemon.
//
// Every endpoint is a row of the route table in routes.go and inherits what the
// server does for each request: an id, the security headers, a write deadline,
// the checks that keep other sites out, a limit on the body, an answer in JSON
// when its handler panics, and the JSON 404 and 405. A handler writes an error
// with the functions of errors.go and never with http.Error.
//
//	s := api.New(options)
//	address, err := s.Listen("127.0.0.1:0")
//	go s.Serve()
//	...
//	err = s.Shutdown(ctx)
//
// The contract is tasks/wire-contract-v1/routes.md.
package api

import (
	"context"
	"net"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/vscarpenter/Signalbox/internal/clock"
)

// tasks/M0-28/spec.md gives the reason for each number.
const (
	readHeaderTimeout = 5 * time.Second
	idleTimeout       = 2 * time.Minute
	maxHeaderBytes    = 64 << 10

	// defaultWriteDeadline is above the slowest answer of an ordinary route,
	// which is a registration that waits for git. It does not end a handler.
	defaultWriteDeadline = 90 * time.Second
)

// Options is what the server needs from the rest of the daemon. Clock and
// ReportPanic are required.
type Options struct {
	// Clock is the clock of the write deadlines. The connection compares them with
	// real time, so behind a listener it must be clock.System(). With the clock of
	// a simulation or of the data, the answers would be cut.
	Clock clock.Clock

	// ReportPanic gets each panic of a handler, on the goroutine of its request,
	// and each panic of a closer. The text of a panic can hold anything, and it
	// goes nowhere else.
	ReportPanic func(PanicReport)

	// CloseStreams and CloseLast are the closers of steps 2 and 4 of Shutdown,
	// each called in this order. A closer that never returns blocks Shutdown.
	CloseStreams []func()
	CloseLast    []func() error

	// DevOrigin is one more origin that may call the API: that of the Vite server
	// in development, such as "http://127.0.0.1:5173". Empty means none. It widens
	// the check of the Origin header and no other.
	DevOrigin string
}

// Server answers the requests of one loopback address.
type Server struct {
	options Options
	http    *http.Server
	hosts   []string // the values of Host that pass; set by Listen, before any request

	mu       sync.Mutex // guards listener
	listener net.Listener

	// longLived ends in step 2 of Shutdown. A handler of a stream or a long poll
	// waits on it beside the context of its request, which outlives step 2.
	longLived    context.Context
	endLongLived context.CancelFunc
	base         context.Context // the parent of the context of every request
	cancelBase   context.CancelFunc

	stopping atomic.Bool   // Shutdown was called
	stopped  chan struct{} // closed when stopErr is set
	stopErr  error         // the result of Shutdown
}

// New returns a server with the route table of the package. It panics when an
// option is missing, when DevOrigin is no http origin on a loopback name with a
// port, and when two patterns conflict.
func New(options Options) *Server {
	s := newServer(options)
	s.install(routes())
	return s
}

func newServer(options Options) *Server {
	if options.Clock == nil || options.ReportPanic == nil {
		panic("api: Options needs a Clock and a ReportPanic")
	}
	if options.DevOrigin != "" && !isDevOrigin(options.DevOrigin) {
		panic("api: Options.DevOrigin is no http origin on a loopback name with a port")
	}
	s := &Server{
		options: options,
		stopped: make(chan struct{}),
		// It has no WriteTimeout and no ReadTimeout. Either would end every
		// stream and every long poll.
		http: &http.Server{
			ReadHeaderTimeout: readHeaderTimeout,
			IdleTimeout:       idleTimeout,
			MaxHeaderBytes:    maxHeaderBytes,
			// Without this, net/http answers OPTIONS * before any middleware.
			DisableGeneralOptionsHandler: true,
		},
	}
	s.longLived, s.endLongLived = context.WithCancel(context.Background())
	s.base, s.cancelBase = context.WithCancel(context.Background())
	s.http.BaseContext = func(net.Listener) context.Context { return s.base }
	return s
}

// install puts the middleware around a router for table. The last line is the
// first that a request meets.
func (s *Server) install(table []route) {
	handler := newRouter(table)
	handler = s.refuseWhenStopping(handler)
	handler = s.checkRequest(handler)
	handler = s.setWriteDeadline(handler)
	handler = setSecurityHeaders(handler) // before a step that could panic, for its 500
	handler = s.recoverPanics(handler)    // around everything that could panic
	handler = giveRequestID(handler)
	s.http.Handler = handler
}

// setWriteDeadline gives each request the default write deadline. A handler that
// waits or works for longer clears it through http.ResponseController, and sets
// another one before it writes.
func (s *Server) setWriteDeadline(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// This fails on a connection that is closed, where writing fails as
		// well, and on a recorder in a test.
		_ = http.NewResponseController(w).SetWriteDeadline(s.options.Clock.Now().Add(defaultWriteDeadline))
		next.ServeHTTP(w, r)
	})
}
