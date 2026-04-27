package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/notgyani69/olympiad/internal/nexus"
)

func main() {
	addr := os.Getenv("NEXUS_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	store := nexus.NewMemoryStore(time.Now)
	service := nexus.NewService(store, nexus.ServiceConfig{
		OTPValidity: 5 * time.Minute,
		TokenTTL:    15 * time.Minute,
	})
	server := nexus.NewServer(service)

	log.Printf("nexus api listening on %s", addr)
	if err := http.ListenAndServe(addr, server.Routes()); err != nil {
		log.Fatal(err)
	}
}
