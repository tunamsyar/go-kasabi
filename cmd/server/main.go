package main

import (
	"fmt"
	"go-kasabi/internal/api"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/ws", api.HandleWebSocket)
	fmt.Println("Listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
