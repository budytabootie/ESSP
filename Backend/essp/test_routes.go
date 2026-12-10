package main

import (
	"fmt"
	"github.com/go-chi/chi/v5"
)

func main() {
	r := chi.NewRouter()
	
	r.Post("/admin/auth/login", func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("HIT /admin/auth/login")
	})
	
	r.Post("/test-auth/login", func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("HIT /test-auth/login")
	})
	
	r.Route("/admin", func(r chi.Router) {
		r.Post("/auth/login", func(w http.ResponseWriter, r *http.Request) {
			fmt.Println("HIT /admin/auth/login inside route")
		})
	})
	
	// Print all routes
	walkFunc := func(method string, route string, handler http.Handler, middlewares ...func(http.Handler) http.Handler) error {
		fmt.Printf("%s %s\n", method, route)
		return nil
	}
	chi.Walk(r, walkFunc)
}
