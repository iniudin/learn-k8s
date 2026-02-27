package main

import (
	"fmt"
	"net/http"
	"time"
)

var isReady bool

func greet(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello World! %s", time.Now())
}

func health(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "OK")
}

func readiness(w http.ResponseWriter, r *http.Request) {
	if isReady {
		fmt.Fprintf(w, "OK")
	} else {
		w.WriteHeader(http.StatusServiceUnavailable)
		fmt.Fprintf(w, "Not ready")
	}
}

func main() {
	go func() {
		time.Sleep(10 * time.Second)
		isReady = true
		fmt.Println("Server starting on :8080")
	}()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /", greet)
	mux.HandleFunc("GET /health", health)
	mux.HandleFunc("GET /ready", readiness)

	http.ListenAndServe(":8080", mux)
}
