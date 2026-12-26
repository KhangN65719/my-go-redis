package main

import (
	"log"
	"net/http"

	"github.com/KhangN65719/my-go-redis/internal/handlers"
)

func main(){
	cache := &handlers.Cache{
		Storage: make(map[string]handlers.Entries),
		MaxEntries: 100000,
	}

	cache.Storage["Name"] = handlers.Entries{Value: "Khang"}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /{key}", cache.Get)
	mux.HandleFunc("POST /{key}/{value}/{TTL}", cache.Set)
	mux.HandleFunc("DELETE /{key}", cache.Delete)

	log.Fatal(http.ListenAndServe(":6379", mux))
}
