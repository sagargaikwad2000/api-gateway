package models

// Configuration represents the configuration for the API gateway.
//
// Fields:
//   - ApplicationConfig: application configuration
//   - LogConfig: log configuration
type Configuration struct {
	ApplicationConfig ApplicationConfig `mapstructure:"application" yaml:"application"`
	LogConfig         LogConfig         `mapstructure:"log" yaml:"log"`
}

// ApplicationConfig represents the application configuration for the API gateway.
//
// Fields:
//   - Host: host of the application
//   - Port: port of the application
type ApplicationConfig struct {
	Host         string `mapstructure:"host" yaml:"host"`
	Port         string `mapstructure:"port" yaml:"port"`
	ProfilerHost string `mapstructure:"profilerHost" yaml:"profilerHost"`
	ProfilerPort string `mapstructure:"profilerPort" yaml:"profilerPort"`
}

// LogConfig represents the log configuration for the API gateway.
//
// Fields:
//   - Level: level of the log
type LogConfig struct {
	Level string `mapstructure:"level" yaml:"level"`
}

// Router represents the router for the API gateway.
//
// Fields:
//   - Routes: list of routes
type Router struct {
	Routes []*Route
}

// Route represents a route for the API gateway.
//
// Fields:
//   - Path: path of the route
//   - Scheme: scheme of the route
//   - UpstreamURL: URL of the upstream service
type Route struct {
	Path        string `yaml:"path"`
	Scheme      string `yaml:"scheme"`
	UpstreamURL string `yaml:"upstreamURL"`
}
