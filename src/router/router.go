package router

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
)

// Router represents the router for the API gateway.
//
// Fields:
//   - Routes: list of routes
type Router struct {
	Routes []*Route `yaml:"routes"`
}

// Route represents a route for the API gateway.
//
// Fields:
//   - Path: path of the route
//   - Proxy: proxy for the route
type Route struct {
	Path  string
	Proxy *httputil.ReverseProxy
}

// NewRouter creates a new router.
//
// Parameters:
//   - none
//
// Returns:
//   - router: new router
//
// Example:
//
//	router := NewRouter()
//	return router, nil
func NewRouter() *Router {
	return &Router{
		Routes: []*Route{},
	}
}

// AddRoute adds a new route to the router and creates a new proxy for the route.
//
// Parameters:
//   - path: path of the route
//   - scheme: scheme of the route
//   - upstreamURL: URL of the upstream service
//
// Returns:
//   - none
//
// Example:
//
//	router.AddRoute("/api/v1/users", "http", "localhost:8080")
func (r *Router) AddRoute(path, scheme, upstreamURL string) {
	proxy := httputil.NewSingleHostReverseProxy(&url.URL{
		Scheme: scheme,
		Host:   upstreamURL,
	})
	r.Routes = append(r.Routes, &Route{Path: path, Proxy: proxy})
}

// ForwardRequest forwards the request to the upstream service.
//
// Parameters:
//   - w: http.ResponseWriter
//   - req: http.Request
//
// Returns:
//   - none
//
// Example:
//
//	router.ForwardRequest(w, req)
func (r *Router) ForwardRequest(w http.ResponseWriter, req *http.Request) {

	route := r.Find(req.URL.Path)

	if route == nil {
		http.NotFound(w, req)
		return
	}

	route.Proxy.ServeHTTP(w, req)
}

// Find finds the route for the given path.
//
// Parameters:
//   - path: path of the request
//
// Returns:
//   - route: route for the given path
//
// Example:
//
//	router.Find("/api/v1/users")
func (r *Router) Find(path string) *Route {
	for i := range r.Routes {
		if strings.HasPrefix(path, r.Routes[i].Path) {
			return r.Routes[i]
		}
	}
	return nil
}
