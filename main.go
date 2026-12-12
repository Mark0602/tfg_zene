package main

import (
	"log"
	"net/http"
)

func main() {
	fs := http.FileServer(http.Dir("."))
	http.Handle("/", fs)
	log.Println("Server started on port :8000...")
	log.Fatal(http.ListenAndServe(":8000", nil))
}
