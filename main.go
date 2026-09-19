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
	SpriteURL string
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

var templates = map[string]*template.Template{}

var pageFiles = []string{
	"index.html",
	"profile.html",
}

func init() {
	for _, page := range pageFiles {
		tmpl := template.Must(template.ParseFiles("templates/layout.html", "templates/"+page))
		templates[page] = tmpl
	}
}

func render(w http.ResponseWriter, page string, data PageData) {
	tmpl, ok := templates[page]
	if !ok {
		http.Error(w, "plantilla no encontrada: "+page, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.ExecuteTemplate(w, "layout.html", data); err != nil {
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

	render(w, "index.html", data)
}

func profileHandler(w http.ResponseWriter, r *http.Request) {
	//if r.URL.Path != "/profile" {
	//	http.NotFound(w, r)
	//	return
	//}

	username := r.URL.Query().Get("user")
	if username == "" {
		username = "Username"
	}

	box := make([]PokeBox, 0, 30)
	for i := 0; i < 30; i++ {
		box = append(box, PokeBox{
			PID:       52 + i,
			Name:      "Bulbasaur",
			BasePrice: 100,
			Shiny:     i%7 == 0, // solo de ejemplo
			SpriteURL: "",       // vendra de la api de los sprites luego
		})
	}

	data := PageData{
		Title:           "PokeLobby - " + username,
		LoggedIn:        false,
		ProfileUsername: "user123",
		ProfilePhotoURL: "",
		Box:             box,
	}

	render(w, "profile.html", data)
}

func main() {
	mux := http.NewServeMux()

	staticFS := http.FileServer(http.Dir("static"))
	mux.Handle("/static/", http.StripPrefix("/static/", staticFS))

	resourcesFS := http.FileServer(http.Dir("resources"))
	mux.Handle("/resources/", http.StripPrefix("/resources/", resourcesFS))

	mux.HandleFunc("/", indexHandler)
	mux.HandleFunc("/profile", profileHandler)

	log.Println("PokeLobby corriendo en http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
