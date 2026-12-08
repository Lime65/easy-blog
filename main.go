package main

import (
	"blog/config"
	"blog/internal/router"
	"log"
)

func main() {
	config.InitConfig()

	if err := config.InitDB(); err != nil {
		log.Fatal(err)
	}

	r := router.New()

	if err := r.Run(config.AppConfig.App.Port); err != nil {
		log.Fatal(err)
	}

}
