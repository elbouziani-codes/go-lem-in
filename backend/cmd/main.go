package main

import (
	"log"
	"net/http"
	"time"

	"lem-in/backend/internal/config"
	"lem-in/backend/internal/transport"
)

func main() {
	cfg := config.Load()
	srv := &http.Server{Addr: cfg.Addr, Handler: transport.NewRouter(), ReadHeaderTimeout: 5 * time.Second}
	log.Printf("lem-in WebSocket listening on %s", cfg.Addr)
	log.Fatal(srv.ListenAndServe())
}
