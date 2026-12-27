package api

import "net/http"

type route struct {
	method  string
	path    string
	handler http.HandlerFunc
}

func (r route) pattern() string { return r.method + " " + r.path }

const apiCatchAll = "/api/"

func routes() []route { return nil }

func newRouter(table []route) http.Handler {
	mux := http.NewServeMux()
	for _, row := range table {
		mux.Handle(row.pattern(), row.handler)
	}
	return mux
}
