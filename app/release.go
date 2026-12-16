// Liberar un Pokemon de la caja propia. No se borra de la base: liberar_pokemon
// lo marca como liberado y desde ahi deja de aparecer en la aplicacion.
package app

import (
	"context"
	"fmt"
	"net/http"
)

func releaseHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	const next = "/profile"

	userID, ok := requireUser(w, r, next)
	if !ok {
		return
	}
	idExistencia, ok := formInt(r, "id_existencia")
	if !ok {
		redirectWithFlash(w, r, next, "error", "Select a Pokémon from your box first.")
		return
	}

	// el nombre se busca antes, para el mensaje
	name := pokemonNameOf(idExistencia)

	// tambien cancela su publicacion y sus ofertas pendientes, si tiene
	if _, err := db.Exec(context.Background(), "SELECT liberar_pokemon($1, $2)", idExistencia, userID); err != nil {
		redirectWithFlash(w, r, next, "error", userMessage(err))
		return
	}

	redirectWithFlash(w, r, next, "success", fmt.Sprintf("You released %s. Bye, %s!", name, name))
}
