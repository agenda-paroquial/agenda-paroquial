package main

import (
	"log"
	"net/http"
	"time"

	"github.com/paroquia/agenda-paroquial/internal/config"
	"github.com/paroquia/agenda-paroquial/server"
)

func main() {
	cfg := config.LoadConfig()
	handler, err := server.New(cfg, true)
	if err != nil {
		log.Fatal(err)
	}
	httpServer := &http.Server{Addr: ":" + cfg.Port, Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 1 << 20}
	log.Fatal(httpServer.ListenAndServe())
}
