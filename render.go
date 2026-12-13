// Carga de plantillas y render de paginas.
package main

import (
	"html/template"
	"net/http"
)

var templates = map[string]*template.Template{}

var pageFiles = []string{
	"index.html",
	"profile.html",
	"market.html",
	"trade.html",
	"dailyshop.html",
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
		http.Error(w, "template not found: "+page, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.ExecuteTemplate(w, "layout.html", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
