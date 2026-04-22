package main

import (
	"html/template"
	"log"
	"net/http"
	"path"
)

type templateHandler struct {
	template string
}

func (th templateHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	log.Printf("Request Recieved for: %s", th.template)
	tmpl, err := template.ParseFiles(th.template)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := tmpl.Execute(w, nil); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func main() {
	mux := http.NewServeMux()

	ih := templateHandler{template: path.Join("site", "templates", "index.html")}
	mux.Handle("GET /{$}", ih)

	fs := http.FileServer(http.Dir("./site/static"))
	mux.Handle("/static/", http.StripPrefix("/static", fs))

	log.Println("Listening on :8080.")
	http.ListenAndServe(":8080", mux)
}
