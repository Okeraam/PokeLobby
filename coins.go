// Recompensa de monedas.
package main

import (
	"context"
	"log"
	"net/http"
)

// reclama las 100 monedas; la base valida que hayan pasado 6 horas
func claimHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}

	userID, ok := sessionUserID(r)
	if !ok {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	conn, err := dbconection()
	if err != nil {
		log.Println("error connecting to the db:", err)
		http.Error(w, "could not connect to the database", http.StatusInternalServerError)
		return
	}
	defer conn.Close(context.Background())

	var balance int
	err = conn.QueryRow(context.Background(), "SELECT reclamar_monedas($1)", userID).Scan(&balance)
	if err != nil {
		log.Println("error claiming coins:", err)
	}

	http.Redirect(w, r, safeNext(r.FormValue("next")), http.StatusSeeOther)
}
