package api

import "net/http"

// Router maps "GET /api/things/{id}" patterns to handlers. Anything that
// matches no route, including a known path with the wrong method, is the
// JSON 404 the Swift server gave.
type Router struct {
	server *Server
	mux    *http.ServeMux
}

func NewRouter(server *Server) *Router {
	return &Router{server: server, mux: http.NewServeMux()}
}

// Handle adds a route answered by a HandlerFunc.
func (r *Router) Handle(pattern string, h HandlerFunc) {
	r.mux.Handle(pattern, r.server.Handle(h))
}

// HandleWriter adds a route answered by a WriterFunc.
func (r *Router) HandleWriter(pattern string, h WriterFunc) {
	r.mux.Handle(pattern, r.server.HandleWriter(h))
}

// HandleHTTP adds a route answered by a plain handler, for files and streams.
func (r *Router) HandleHTTP(pattern string, h http.Handler) {
	r.mux.Handle(pattern, h)
}

func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	if _, pattern := r.mux.Handler(req); pattern == "" {
		r.server.WriteError(w, req, Fail(http.StatusNotFound, "Not Found"))
		return
	}
	r.mux.ServeHTTP(w, req)
}
