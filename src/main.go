package main

import (
	"fmt"
	"log"

	"github.com/sagargaikwad2000/api-gateway/src/configuration"
	"github.com/sagargaikwad2000/api-gateway/src/constants"
	"github.com/sagargaikwad2000/api-gateway/src/models"
	"github.com/sagargaikwad2000/api-gateway/src/router"
)

var cfg *models.Configuration

func init() {
	var err error
	cfg, err = configuration.Load(constants.DefaultConfigFile)
	if err != nil {
		log.Fatalf("load configuration: %v", err)
	}
}

func main() {

	routes, err := router.LoadRoutes(constants.DefaultRoutesFile)
	if err != nil {
		log.Fatalf("load routes: %v", err)
	}

	router := router.NewRouter()
	for _, route := range routes.Routes {
		router.AddRoute(route.Path, route.Method, route.UpstreamURL)
	}

	for _, route := range router.Routes {
		fmt.Println(route.Path, route.Method, route.UpstreamURL)
	}
}
