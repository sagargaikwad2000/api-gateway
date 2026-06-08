package main

import (
	"fmt"
	"log"
	"os"

	"github.com/sagargaikwad2000/api-gateway/src/config"
	"github.com/sagargaikwad2000/api-gateway/src/constants"
	"github.com/sagargaikwad2000/api-gateway/src/models"
)

var cfg *models.Configuration

func init() {
	var err error
	cfg, err = config.Load(constants.DefaultConfigFile)
	if err != nil {
		log.Fatalf("load configuration: %v", err)
	}
}

func main() {

	fmt.Fprintf(os.Stdout, "host=%s port=%s log_level=%s\n",
		cfg.ApplicationConfig.Host,
		cfg.ApplicationConfig.Port,
		cfg.LogConfig.Level,
	)
}
