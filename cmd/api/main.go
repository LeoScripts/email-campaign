package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi"
)

func main() {
	r := chi.NewRouter()
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("olaaaaaaaaaaa!"))
	})

	if err := http.ListenAndServe(":7777", r); err != nil {
		log.Fatalf("fail server run: %v", err)
	}

}
