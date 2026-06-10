package main

import (
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/sagargaikwad2000/api-gateway/src/configuration"
	"github.com/sagargaikwad2000/api-gateway/src/constants"
	"github.com/sagargaikwad2000/api-gateway/src/models"
	"github.com/sagargaikwad2000/api-gateway/src/server"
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

	// routes, err := router.LoadRoutes(constants.DefaultRoutesFile)
	// if err != nil {
	// 	log.Fatalf("load routes: %v", err)
	// }

	// router := router.NewRouter()
	// for _, route := range routes.Routes {
	// 	router.AddRoute(route.Path, route.Method, route.UpstreamURL)
	// }

	// for _, route := range router.Routes {
	// 	fmt.Println(route.Path, route.Method, route.UpstreamURL)
	// }

	// start server
	server := server.NewServer(":8080")
	go func() {
		err := server.Start()
		if err != nil {
			log.Fatalf("start server: %v", err)
		}
	}()

	server.AddRoute("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Hello, World!"))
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
