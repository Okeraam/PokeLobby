// Pagina de inicio.
package main

import (
	"context"
	"log"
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

	conn, err := dbconection()
	if err != nil {
		// la pagina de inicio se puede ver aunque no haya base de datos
		log.Println("error connecting to the db:", err)
	} else {
		defer conn.Close(context.Background())
		loadSession(w, r, conn, &data)
	}

	render(w, "index.html", data)
}
