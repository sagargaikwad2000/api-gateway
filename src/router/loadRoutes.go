package router

import (
	"os"

	"gopkg.in/yaml.v3"
)

// LoadRoutes loads routes from a YAML file.
//
// Parameters:
//   - configPath: path to the YAML file
//
// Returns:
//   - routes: list of routes
//   - error: error if any
//
// Example:
//
//	result, err := LoadRoutes("config.yaml")
//	if err != nil {
//		log.Fatalf("load routes: %v", err)
//	}
//	return routes, nil
func LoadRoutes(configPath string) (*Router, error) {

	var routes Router
	content, err := os.ReadFile(configPath)
	if err != nil {
		return nil, err
	}

	err = yaml.Unmarshal(content, &routes)
	if err != nil {
		return nil, err
	}
	return &routes, nil
}
