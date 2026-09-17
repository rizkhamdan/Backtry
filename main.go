package main

import (
	"fmt"
	"log"
	"net/http"
)

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	fmt.Fprintln(w, "Hello")
}


func respHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain: charseet=utf-8")

	fmt.Fprintf(w, "=== Client Details ===\n")
	fmt.Fprintf(w, "Remote IP & Port: %s\n\n", r.RemoteAddr)

	fmt.Fprintf(w, "=== Request Headers ===\n")

	for key, values := range r.Header {
		for _, value := range values {
			fmt.Fprintf(w, "%s: %s\n", key, value)
		}
	}
}


func main() {
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/resp", respHandler)


	addr := "0.0.0.0:80"
	fmt.Printf("Server running ...")

	err := http.ListenAndServe(addr, nil)
	if err != nil {
		log.Fatalf("Failed to start server %v\n", err)
	}
}