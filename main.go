package main

import (
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"strconv"
)

// randomHandler обрабатывает GET /random/{n} и возвращает случайное число от 1 до n.
func randomHandler(w http.ResponseWriter, r *http.Request) {
	n, err := strconv.Atoi(r.PathValue("n"))
	if err != nil || n < 1 {
		http.Error(w, "n must be a positive integer", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintf(w, "%d", rand.Intn(n)+1)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /random/{n}", randomHandler)

	const addr = ":8080"
	log.Printf("github app started on http://localhost%s\n", addr)
	log.Printf("It is new fucking disgusting bracn\n")

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}
