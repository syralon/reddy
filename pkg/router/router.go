package router

import (
	"net/http"
	"strings"
)

type route struct {
	pattern string
	handler http.Handler
}

type Router struct {
	routes []*route
}

func New() *Router {
	return &Router{}
}

func (r *Router) Route(pattern string, handler http.Handler) *Router {
	r.routes = append(r.routes, &route{pattern: pattern, handler: handler})
	return r
}

func (r *Router) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	for _, rou := range r.routes {
		if strings.HasPrefix(request.URL.Path, rou.pattern) {
			rou.handler.ServeHTTP(writer, request)
			return
		}
	}
	http.NotFound(writer, request)
}
