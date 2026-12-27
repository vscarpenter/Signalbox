package api

import (
	"net/http"
	"path"
	"slices"
	"strings"

	"github.com/vscarpenter/Signalbox/internal/domain"
)

// route is one row of the route table.
type route struct {
	method    string
	path      string // a clean path under /api/v1, with a wildcard such as {id} for each parameter
	bodyLimit int64  // the largest body in bytes; 0 refuses every body
	handler   http.HandlerFunc
}

func (r route) pattern() string { return r.method + " " + r.path }

// apiCatchAll matches every path under /api that no row matches. It is no row
// itself.
const apiCatchAll = "/api/"

// routes returns the route table. It must list the rows of
// tasks/wire-contract-v1/routes.md that are built, and it has none yet.
func routes() []route { return nil }

// newRouter registers every pattern of the package. No other function may
// register one, and a source scan in the tests enforces that. It panics when
// two patterns conflict.
func newRouter(table []route) http.Handler {
	mux := http.NewServeMux()
	methods := []string{http.MethodHead} // a GET row serves HEAD as well
	for _, row := range table {
		mux.Handle(row.pattern(), limitBody(row.bodyLimit, row.handler))
		if !slices.Contains(methods, row.method) {
			methods = append(methods, row.method)
		}
	}
	slices.Sort(methods)
	mux.HandleFunc(apiCatchAll, func(w http.ResponseWriter, r *http.Request) {
		allowed := methodsOfPath(mux, methods, r)
		if len(allowed) == 0 {
			writeNotFound(w)
			return
		}
		w.Header().Set("Allow", strings.Join(allowed, ", "))
		writeError(w, domain.ErrorCodeMethodNotAllowed, "This path does not take this method.")
	})
	return refuseUncleanPaths(mux)
}

// methodsOfPath returns those of the methods under which a row matches the
// path of r. The mux decides, so that it and the 405 cannot disagree.
func methodsOfPath(mux *http.ServeMux, methods []string, r *http.Request) []string {
	var matching []string
	for _, method := range methods {
		_, pattern := mux.Handler(&http.Request{Method: method, Host: r.Host, URL: r.URL})
		if pattern != apiCatchAll {
			matching = append(matching, method)
		}
	}
	return matching
}

// refuseUncleanPaths answers 404 for a path under /api that the mux would
// redirect to its clean form, or would not see as one under /api. Both answers
// of the mux are not JSON.
func refuseUncleanPaths(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		decoded := r.URL.Path
		if decoded != "/api" && !strings.HasPrefix(decoded, apiCatchAll) {
			next.ServeHTTP(w, r)
			return
		}
		// The mux splits the path before it decodes it. To it, /api%2Fv1 is a
		// single segment.
		if path.Clean(decoded) != decoded || !strings.HasPrefix(r.URL.EscapedPath(), apiCatchAll) {
			writeNotFound(w)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeNotFound(w http.ResponseWriter) {
	writeError(w, domain.ErrorCodeNotFound, "Nothing exists at this path.")
}
