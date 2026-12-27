package api

import (
	"errors"
	"testing"
)

func TestListenRefusals(t *testing.T) {
	t.Run("should_refuse_to_listen_when_address_is_not_loopback", func(t *testing.T) {
		for _, address := range []string{
			"0.0.0.0:0", ":0", "[::]:0", // every address of the machine
			"192.0.2.1:0", "[2001:db8::1]:0", "[::ffff:192.0.2.1]:0", // documentation ranges
			"192.168.255.254:0", "10.255.255.254:0", "169.254.1.1:0", "[fe80::1]:0", // private and link-local
			"126.255.255.255:0", "128.0.0.1:0", // the neighbours of 127.0.0.0/8
			"localhost:0", "example.test:0", // names, whatever they resolve to
			"127.0.0.1", "127.0.0.1:", "127.0.0.1:65536", "127.0.0.1:http", "127.1:0", "", // no literal address with a port
		} {
			s := testServer(t, Options{})
			bound, err := s.Listen(address)
			if !errors.Is(err, ErrNotLoopback) || bound != nil {
				t.Errorf("Listen(%q) = %v, %v, want the error %q", address, bound, err, ErrNotLoopback)
			}
			if s.listener != nil {
				t.Errorf("Listen(%q) left an open listener", address)
				s.listener.Close()
			}
		}
	})
	t.Run("should_return_an_error_when_serve_is_called_without_a_listener", func(t *testing.T) {
		if err := testServer(t, Options{}).Serve(); err == nil {
			t.Error("no error, want one")
		}
	})
}
