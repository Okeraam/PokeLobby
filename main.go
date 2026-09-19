package main

import (
	"html/template"
	"log"
	"net/http"
)

type PokeBox struct {
	PID       int
	Name      string
	BasePrice int
	Shiny     bool
	SpriteUrl string
}

type PageData struct {
	Title           string
	LoggedIn        bool
	Username        string
	Coins           int
	ProfileUsername string
	ProfilePhotoURL string
	Box             []PokeBox
}

var templates *template.Template

func init() {
	templates = template.Must(template.ParseGlob("templates/*.html"))
}

func render(w http.ResponseWriter, page string, data PageData) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	err := templates.ExecuteTemplate(w, page, data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func indexHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	data := PageData{
		Title:    "PokeLobby",
		LoggedIn: false,
	}

	render(w, "layout.html", data)
}

func main() {
	mux := http.NewServeMux()

	staticFS := http.FileServer(http.Dir("static"))
	mux.Handle("/static/", http.StripPrefix("/static/", staticFS))

	resourcesFS := http.FileServer(http.Dir("resources"))
	mux.Handle("/resources/", http.StripPrefix("/resources/", resourcesFS))

	mux.HandleFunc("/", indexHandler)

	log.Println("PokeLobby corriendo en http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
