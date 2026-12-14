// Carga de plantillas y render de paginas.
package app

import (
	"bytes"
	"html/template"
	"log"
	"net/http"

	"pokelobby"
)

var templates = map[string]*template.Template{}

var pageFiles = []string{
	"index.html",
	"profile.html",
	"market.html",
	"trade.html",
	"dailyshop.html",
	"tradeoffer.html",
	"offers.html",
	"admin.html",
}

// funciones que se pueden usar dentro de las plantillas
var templateFuncs = template.FuncMap{
	// estado de una propuesta (enum de la base) en ingles
	"offerStatus": func(estado string) string {
		switch estado {
		case "pendiente":
			return "Pending"
		case "aceptada":
			return "Accepted"
		case "rechazada":
			return "Rejected"
		case "cancelada":
			return "Cancelled"
		}
		return estado
	},
}

func init() {
	for _, page := range pageFiles {
		tmpl := template.Must(template.New("layout.html").Funcs(templateFuncs).
			ParseFS(pokelobby.Files, "templates/layout.html", "templates/"+page))
		templates[page] = tmpl
	}
}

func render(w http.ResponseWriter, page string, data PageData) {
	tmpl, ok := templates[page]
	if !ok {
		http.Error(w, "template not found: "+page, http.StatusInternalServerError)
		return
	}

	// primero se dibuja completa en memoria: si la plantilla falla a la mitad,
	// no se manda media pagina y el error queda en el log
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, "layout.html", data); err != nil {
		log.Printf("error rendering %s: %v", page, err)
		http.Error(w, "error loading the page", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	buf.WriteTo(w)
}
