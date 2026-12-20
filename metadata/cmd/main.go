package main

import (
	"log"
	"net/http"

	"movieapp/metadata/internal/controller/metadata"
	httphandler "movieapp/metadata/internal/handler/http"
	"movieapp/metadata/internal/repository/memory"
)

func main() {
	log.Println("Starting the metadata service")
	repo := memory.New()
	ctrl := metadata.New(repo)
	h := httphandler.New(ctrl)
	http.Handle("/metadata", http.HandlerFunc(h.GetMetadata))
	if err := http.ListenAndServe(":8081", nil); err != nil {
		panic(err)
	}
}
