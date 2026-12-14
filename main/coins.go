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

	var balance int
	err := db.QueryRow(context.Background(), "SELECT reclamar_monedas($1)", userID).Scan(&balance)
	if err != nil {
		log.Println("error claiming coins:", err)
	}

	http.Redirect(w, r, safeNext(r.FormValue("next")), http.StatusSeeOther)
}
