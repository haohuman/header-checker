package main

import (
	"fmt"
	"log"
	"net/http"
)

func recoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("panic recovered: %v", err)
				http.Error(w, "internal server error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func headerHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("received request")
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintf(w, "Method: %s\nPath: %s\n\n", r.Method, r.URL.Path)
	for name, values := range r.Header {
		for _, value := range values {
			log.Printf("%s: %s", name, value)
			fmt.Fprintf(w, "%s: %s\n", name, value)
		}
	}
}

func main() {
	http.Handle("/", recoverMiddleware(http.HandlerFunc(headerHandler)))
	log.Println("listening on :8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal(err)
	}
}
