// Pagina de inicio.
package main

import (
	"net/http"
)

func indexHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	data := PageData{
		Title: "PokeLobby",
	}

	loadSession(w, r, &data)

	render(w, "index.html", data)
}
