package router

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
//   - Method: method of the route
//   - UpstreamURL: URL of the upstream service
type Route struct {
	Path        string `yaml:"path"`
	Method      string `yaml:"method"`
	UpstreamURL string `yaml:"upstreamURL"`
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

// AddRoute adds a new route to the router.
//
// Parameters:
//   - path: path of the route
//   - method: method of the route
//   - upstreamURL: URL of the upstream service
//
// Returns:
//   - none
//
// Example:
//
//	router.AddRoute("/api/v1/users", "GET", "http://localhost:8080")
func (r *Router) AddRoute(path, method, upstreamURL string) {
	r.Routes = append(r.Routes, &Route{Path: path, Method: method, UpstreamURL: upstreamURL})
}

func (r *Router) ForwardRequest() error {
	panic("implement me")
}
