// Acciones del Market y de Trade: comprar, publicar y cancelar publicaciones.
package main

import (
	"context"
	"fmt"
	"log"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
)

// lee un entero de un formulario
func formInt(r *http.Request, name string) (int, bool) {
	n, err := strconv.Atoi(strings.TrimSpace(r.FormValue(name)))
	return n, err == nil
}

// nombre de la especie de un Pokemon concreto, para los mensajes
func pokemonNameOf(conn *pgx.Conn, idExistencia int) string {
	var name string
	err := conn.QueryRow(
		context.Background(),
		`SELECT p.nombre_poke FROM pokemon_existencia e
		   JOIN pokemon p ON p.id_pokemon = e.id_pokemon
		  WHERE e.id_existencia = $1`,
		idExistencia,
	).Scan(&name)
	if err != nil {
		return "the Pokémon"
	}
	return name
}

// comprar una publicacion de venta del Market
func marketBuyHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	next := r.FormValue("next")
	if next == "" {
		next = "/market"
	}

	userID, ok := requireUser(w, r, next)
	if !ok {
		return
	}
	listingID, ok := formInt(r, "id_publicacion")
	if !ok {
		redirectWithFlash(w, r, next, "error", "That listing doesn't exist.")
		return
	}

	conn, err := dbconection()
	if err != nil {
		log.Println("error connecting to the db:", err)
		http.Error(w, "could not connect to the database", http.StatusInternalServerError)
		return
	}
	defer conn.Close(context.Background())

	var idExistencia int
	err = conn.QueryRow(context.Background(), "SELECT comprar_publicacion($1, $2)", listingID, userID).Scan(&idExistencia)
	if err != nil {
		redirectWithFlash(w, r, next, "error", userMessage(err))
		return
	}

	redirectWithFlash(w, r, next, "success",
		fmt.Sprintf("You bought %s! It's now in your box.", pokemonNameOf(conn, idExistencia)))
}

// poner en venta un Pokemon de la caja propia
func sellHandler(w http.ResponseWriter, r *http.Request) {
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
	price, ok := formInt(r, "price")
	if !ok {
		redirectWithFlash(w, r, next, "error", "Enter a valid price.")
		return
	}
	// la columna es integer: un numero mas grande ni siquiera llega a la base
	if price > math.MaxInt32 {
		redirectWithFlash(w, r, next, "error", "That price is too high.")
		return
	}

	conn, err := dbconection()
	if err != nil {
		log.Println("error connecting to the db:", err)
		http.Error(w, "could not connect to the database", http.StatusInternalServerError)
		return
	}
	defer conn.Close(context.Background())

	// el trigger valida que sea el dueño; el CHECK, que el precio sea > 0
	_, err = conn.Exec(
		context.Background(),
		`INSERT INTO publicacion (id_existencia, id_usuario_publicador, tipo, precio)
		 VALUES ($1, $2, 'venta', $3)`,
		idExistencia, userID, price,
	)
	if err != nil {
		redirectWithFlash(w, r, next, "error", userMessage(err))
		return
	}

	redirectWithFlash(w, r, next, "success",
		fmt.Sprintf("%s is now for sale for %d pc.", pokemonNameOf(conn, idExistencia), price))
}

// publicar un intercambio: se ofrece un Pokemon de la caja a cambio de una especie
func tradePublishHandler(w http.ResponseWriter, r *http.Request) {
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
	wanted := strings.TrimSpace(r.FormValue("wanted"))
	if wanted == "" {
		redirectWithFlash(w, r, next, "error", "Write the Pokémon you want in exchange.")
		return
	}
	wantedShiny := optShiny(r.FormValue("wanted_shiny")) // nil = da igual

	conn, err := dbconection()
	if err != nil {
		log.Println("error connecting to the db:", err)
		http.Error(w, "could not connect to the database", http.StatusInternalServerError)
		return
	}
	defer conn.Close(context.Background())

	var wantedID int
	var wantedName string
	err = conn.QueryRow(
		context.Background(),
		"SELECT id_pokemon, nombre_poke FROM pokemon WHERE lower(nombre_poke) = lower($1)",
		wanted,
	).Scan(&wantedID, &wantedName)
	if err == pgx.ErrNoRows {
		redirectWithFlash(w, r, next, "error", fmt.Sprintf("There is no Pokémon called %q.", wanted))
		return
	}
	if err != nil {
		redirectWithFlash(w, r, next, "error", userMessage(err))
		return
	}

	_, err = conn.Exec(
		context.Background(),
		`INSERT INTO publicacion (id_existencia, id_usuario_publicador, tipo, id_poke_pedido, pedido_shiny)
		 VALUES ($1, $2, 'intercambio', $3, $4)`,
		idExistencia, userID, wantedID, wantedShiny,
	)
	if err != nil {
		redirectWithFlash(w, r, next, "error", userMessage(err))
		return
	}

	redirectWithFlash(w, r, next, "success",
		fmt.Sprintf("%s is now up for trade for a %s.", pokemonNameOf(conn, idExistencia), wantedName))
}

// cancelar una publicacion propia (venta o intercambio)
func cancelListingHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	next := r.FormValue("next")
	if next == "" {
		next = "/profile"
	}

	userID, ok := requireUser(w, r, next)
	if !ok {
		return
	}
	listingID, ok := formInt(r, "id_publicacion")
	if !ok {
		redirectWithFlash(w, r, next, "error", "That listing doesn't exist.")
		return
	}

	conn, err := dbconection()
	if err != nil {
		log.Println("error connecting to the db:", err)
		http.Error(w, "could not connect to the database", http.StatusInternalServerError)
		return
	}
	defer conn.Close(context.Background())

	// las propuestas pendientes se cancelan solas (trigger)
	tag, err := conn.Exec(
		context.Background(),
		`UPDATE publicacion SET estado = 'cancelada', fecha_cierre = now()
		  WHERE id_publicacion = $1 AND id_usuario_publicador = $2 AND estado = 'activa'`,
		listingID, userID,
	)
	if err != nil {
		redirectWithFlash(w, r, next, "error", userMessage(err))
		return
	}
	if tag.RowsAffected() == 0 {
		redirectWithFlash(w, r, next, "error", "That listing is no longer active.")
		return
	}

	redirectWithFlash(w, r, next, "success", "Listing cancelled.")
}
