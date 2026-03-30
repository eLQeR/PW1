package main

import (
	"fmt"
	"log"
	"net/http"

	"lab1_go/internal/handler"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/task1", handler.Task1Handler)
	mux.HandleFunc("POST /api/task2", handler.Task2Handler)
	mux.Handle("GET /", http.FileServer(http.Dir("static")))

	addr := ":8081"
	fmt.Printf("Server starting at http://localhost%s\n", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
