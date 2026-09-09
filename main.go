package main

import (
	"doceaurora.local/app/bootstrap"
	"doceaurora.local/app/config"
	"fmt"
	"log"
)

func main() {
	app := bootstrap.NewApplication()
	cfg := config.Get()
	addr := fmt.Sprintf("%s:%s", cfg.AppHost, cfg.AppPort)

	if cfg.DevMode {
		log.Fatal(app.Listen(addr))
	} else {
		log.Fatal(app.ListenTLS(addr, cfg.CertFilePath, cfg.KeyFilePath))
	}
}
