package main

import (
	"log"
	"net/http"
	"os"

	"plateturnover/internal/httpapi"
	"plateturnover/internal/service"
	memory "plateturnover/internal/store"
)

func main() {
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}

	st := memory.NewStore()
	svc := service.NewService(st)
	h := httpapi.NewHandler(svc)

	log.Printf("printing plate turnover service listening on %s", addr)
	if err := http.ListenAndServe(addr, h); err != nil {
		log.Fatal(err)
	}
}
