package main

import (
	"fmt"
	"log"
	"net/http"
	_ "net/http/pprof"
	"os"
	"os/signal"
	"syscall"

	"github.com/sagargaikwad2000/api-gateway/src/configuration"
	"github.com/sagargaikwad2000/api-gateway/src/constants"
	"github.com/sagargaikwad2000/api-gateway/src/models"
	routerPkg "github.com/sagargaikwad2000/api-gateway/src/router"
	"github.com/sagargaikwad2000/api-gateway/src/server"
)

var cfg *models.Configuration
var routes *models.Router

func init() {
	var err error
	cfg, err = configuration.Load(constants.DefaultConfigFile)
	if err != nil {
		log.Fatalf("load configuration: %v", err)
	}

	routes, err = configuration.LoadRoutes(constants.DefaultRoutesFile)
	if err != nil {
		log.Fatalf("load routes: %v", err)
	}
}

func main() {

	// add routes to router
	router := routerPkg.NewRouter()
	for _, route := range routes.Routes {
		router.AddRoute(route.Path, route.Scheme, route.UpstreamURL)
	}

	// start server
	addr := fmt.Sprintf("%s:%s", cfg.ApplicationConfig.Host, cfg.ApplicationConfig.Port)
	server := server.NewServer(addr)
	go func() {
		err := server.Start()
		if err != nil {
			log.Fatalf("start server: %v", err)
		}
	}()

	// profiling server
	go func() {
		addr := fmt.Sprintf("%s:%s", cfg.ApplicationConfig.ProfilerHost, cfg.ApplicationConfig.ProfilerPort)
		err := http.ListenAndServe(addr, nil)
		if err != nil {
			log.Fatalf("start profiling server: %v", err)
		}
	}()

	server.AddRoute("/", func(w http.ResponseWriter, r *http.Request) {
		router.ForwardRequest(w, r)
	})

	// wait for signal to stop
	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, syscall.SIGINT, syscall.SIGTERM)
	<-signalChan

	// stop server
	err := server.Stop()
	if err != nil {
		log.Fatalf("stop server: %v", err)
	}

	log.Println("Server stopped")
}
