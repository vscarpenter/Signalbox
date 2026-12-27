package api

import "net/http"

func setSecurityHeaders(next http.Handler) http.Handler { return next }

func (s *Server) checkRequest(next http.Handler) http.Handler { return next }

func loopbackHosts(port string) []string { return nil }
