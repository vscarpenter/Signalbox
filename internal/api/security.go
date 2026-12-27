package api

import (
	"mime"
	"net/http"
	"net/url"
	"path"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/vscarpenter/Signalbox/internal/domain"
)

// This file is the request floor of tasks/security-baseline/spec.md, section 4.
// A browser runs pages that the operator does not trust, and each of them can
// send requests to a loopback port. What is malformed, sent twice, empty or
// unknown is refused. tasks/M0-29/spec.md has the cases.

const contentSecurityPolicy = "default-src 'self'; frame-ancestors 'none'; base-uri 'none'"

// setSecurityHeaders sets the headers that every answer has. Outside /api the
// handler chooses the Cache-Control.
func setSecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := w.Header()
		header.Set("Content-Security-Policy", contentSecurityPolicy)
		header.Set("X-Content-Type-Options", "nosniff")
		header.Set("Referrer-Policy", "no-referrer")
		if underAPI(r) {
			header.Set("Cache-Control", "no-store")
		}
		next.ServeHTTP(w, r)
	})
}

// checkRequest refuses a request that a page of another site could have sent.
// It runs before routing, so it says nothing about which paths exist.
func (s *Server) checkRequest(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case !s.hasOwnHost(r):
			refuse(w, r, domain.ErrorCodeHostNotAllowed, "The daemon answers only under its own loopback address and port.")
		case underAPI(r) && !s.hasOwnOrigin(r):
			refuse(w, r, domain.ErrorCodeForbiddenOrigin, "The daemon takes no request from another site.")
		case isWrite(r.Method) && !hasJSONType(r):
			refuse(w, r, domain.ErrorCodeUnsupportedMediaType, "A write needs the content type application/json.")
		default:
			next.ServeHTTP(w, r)
		}
	})
}

// refuse answers without waiting for the body. net/http would otherwise read it
// before it sends the answer, and wait for one that never comes.
func refuse(w http.ResponseWriter, r *http.Request, code domain.ErrorCode, message string) {
	if r.ContentLength != 0 { // -1 for a body in chunks
		w.Header().Set("Connection", "close")
	}
	writeError(w, code, message)
}

// loopbackHosts returns the values of Host that name this server when it has
// port. A name that is rebound to loopback is none of them, nor is the port of a
// tunnel that ends here.
func loopbackHosts(port string) []string {
	return []string{"127.0.0.1:" + port, "localhost:" + port, "[::1]:" + port}
}

// hasOwnHost compares the whole value. When the request target names a host,
// net/http puts that one into r.Host and drops the Host header, so nobody can
// check the header. Only a client that takes the daemon for a proxy does this.
func (s *Server) hasOwnHost(r *http.Request) bool {
	return r.URL.Host == "" && slices.Contains(s.hosts, r.Host)
}

// hasOwnOrigin reports whether the request comes from the page of the daemon, or
// from a program that is no browser and sends neither header. Another loopback
// port is the same site, so "same-site" does not pass.
//
// http.CrossOriginProtection is no replacement: it lets every GET pass, and an
// Origin that only has the same host.
func (s *Server) hasOwnOrigin(r *http.Request) bool {
	origins := []string{"http://" + r.Host}
	if s.options.DevOrigin != "" { // an Origin header can be empty as well
		origins = append(origins, s.options.DevOrigin)
	}
	return absentOrOneOf(r, "Sec-Fetch-Site", "same-origin", "none") && absentOrOneOf(r, "Origin", origins...)
}

// absentOrOneOf reports whether the header was not sent, or once and with one of
// the values.
func absentOrOneOf(r *http.Request, name string, values ...string) bool {
	sent := r.Header.Values(name)
	return len(sent) == 0 || len(sent) == 1 && slices.Contains(values, sent[0])
}

// underAPI reports whether the rules for /api hold for the path of r. It takes in
// every path that the router could clean or decode to one under /api, so that
// the two cannot disagree.
func underAPI(r *http.Request) bool {
	return spellsAPI(r.URL.Path, r.URL.EscapedPath())
}

// spellsAPI takes both forms of the path, because the router cleans the escaped
// one and decodes it afterwards. To it, /x%2Fy/../api is /api. Decoded first, the
// same path is /x/api.
func spellsAPI(decoded, escaped string) bool {
	routed, err := url.PathUnescape(path.Clean(escaped))
	if err != nil {
		return true // nobody can say what it names; net/http lets no such path through
	}
	for _, spelling := range []string{decoded, path.Clean(decoded), routed} {
		if spelling == "/api" || strings.HasPrefix(spelling, apiCatchAll) {
			return true
		}
	}
	return false
}

func isWrite(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	}
	return false
}

// hasJSONType reports whether the body is declared as JSON. A page can send a
// form or plain text to any address without asking first, but not this type.
func hasJSONType(r *http.Request) bool {
	sent := r.Header.Values("Content-Type")
	if len(sent) != 1 || strings.ContainsFunc(sent[0], isMisread) {
		return false
	}
	mediaType, parameters, err := mime.ParseMediaType(sent[0])
	if err != nil || mediaType != "application/json" {
		return false
	}
	charset, given := parameters["charset"]
	return !given || strings.EqualFold(charset, "utf-8") // the decoders read UTF-8
}

// isMisread finds what mime.ParseMediaType gives no error for: it drops a
// charset* that it cannot decode, and it reads U+0130 as an i.
func isMisread(letter rune) bool {
	return letter == '*' || letter > unicode.MaxASCII
}

// isDevOrigin reports whether origin is http:// with one of the names of
// loopbackHosts and a port, written as a browser writes it. A path, a user, a
// wildcard or a name in capitals would never match the Origin of a request.
func isDevOrigin(origin string) bool {
	host, isHTTP := strings.CutPrefix(origin, "http://")
	port := host[strings.LastIndexByte(host, ':')+1:]
	number, err := strconv.ParseUint(port, 10, 16)
	return isHTTP && err == nil && number != 0 && strconv.FormatUint(number, 10) == port &&
		slices.Contains(loopbackHosts(port), host)
}
