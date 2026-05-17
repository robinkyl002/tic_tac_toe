package main

import (
	"fmt"
	"log"
	"net/http"
	"text/template"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", homeHandler)

	fs := http.FileServer(http.Dir("internal/static"))
	mux.Handle("GET /static/", http.StripPrefix("/static/", fs))
	http.ListenAndServe(":8080", mux)
	log.Println("started listening on localhost:8080")
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	files := []string{
		"./internal/templates/home.html",
	}
	homeTemplate, err := template.ParseFiles(files...)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}

	homeTemplate.Execute(w, nil)
	fmt.Fprintln(w, "Hello from Go")
}
