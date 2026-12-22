package main

import (
	"log"
	"net/http"

	"github.com/KhangN65719/my-go-redis/internal/handlers"
)

func main(){
	cache := &handlers.Cache{
		Storage: make(map[string]string),
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /{key}", cache.Get)
	mux.HandleFunc("POST /{key}/{value}", cache.Set)
	mux.HandleFunc("DELETE /{key}", cache.Delete)

	log.Fatal(http.ListenAndServe(":6379", mux))
}
