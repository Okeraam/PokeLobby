// Daily Shop.
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
)

func dailyHandler(w http.ResponseWriter, r *http.Request) {
	data := PageData{
		Title: "PokeLobby - DailyShop",
	}

	conn, err := dbconection()
	if err != nil {
		log.Println("error connecting to the db:", err)
		http.Error(w, "could not connect to the database", http.StatusInternalServerError)
		return
	}
	defer conn.Close(context.Background())

	loadSession(w, r, conn, &data)
	userID, _ := sessionUserID(r) // 0 si no hay sesion: nada aparece como comprado

	// articulos de la rotacion vigente (es la misma para todos)
	rows, err := conn.Query(
		context.Background(),
		`SELECT t.id_tienda, p.nombre_poke, t.precio, t.es_shiny,
		        COALESCE(CASE WHEN t.es_shiny THEN p.spriteshiny_url ELSE p.sprite_url END, ''),
		        t.stock,
		        (SELECT count(*) FROM compra_tienda c
		          WHERE c.id_tienda = t.id_tienda AND c.id_usuario = $1) >= t.limite_por_usuario
		   FROM tienda_diaria t
		   JOIN rotacion_tienda r ON r.id_rotacion = t.id_rotacion
		   JOIN pokemon p         ON p.id_pokemon = t.id_pokemon
		  WHERE now() >= r.fecha_inicio AND now() < r.fecha_fin
		  ORDER BY t.precio, t.id_tienda`,
		userID,
	)
	if err != nil {
		log.Println("error loading daily shop:", err)
		http.Error(w, "error loading the shop", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var item ShopItem
		if err := rows.Scan(&item.ID, &item.Name, &item.Price, &item.Shiny, &item.SpriteURL, &item.Stock, &item.Bought); err != nil {
			log.Println("error reading shop item:", err)
			http.Error(w, "error loading the shop", http.StatusInternalServerError)
			return
		}
		item.SoldOut = item.Stock != nil && *item.Stock <= 0
		data.DailyShop = append(data.DailyShop, item)
	}
	if err := rows.Err(); err != nil {
		log.Println("error reading daily shop:", err)
		http.Error(w, "error loading the shop", http.StatusInternalServerError)
		return
	}

	// cuanto falta para que cambie la tienda
	var secondsLeft int
	err = conn.QueryRow(
		context.Background(),
		`SELECT EXTRACT(EPOCH FROM fecha_fin - now())::int
		   FROM rotacion_tienda WHERE now() >= fecha_inicio AND now() < fecha_fin`,
	).Scan(&secondsLeft)
	if err == nil {
		data.NextRotation = fmt.Sprintf("%dh %02dm", secondsLeft/3600, (secondsLeft%3600)/60)
	}

	render(w, "dailyshop.html", data)
}

// comprar un articulo de la tienda (POST /dailyshop/buy)
func shopBuyHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	const next = "/dailyshop"

	userID, ok := requireUser(w, r, next)
	if !ok {
		return
	}
	itemID, ok := formInt(r, "id_tienda")
	if !ok {
		redirectWithFlash(w, r, next, "error", "That item isn't in the shop.")
		return
	}

	conn, err := dbconection()
	if err != nil {
		log.Println("error connecting to the db:", err)
		http.Error(w, "could not connect to the database", http.StatusInternalServerError)
		return
	}
	defer conn.Close(context.Background())

	// la funcion valida stock, limite por usuario, monedas y caja llena
	var idExistencia int
	err = conn.QueryRow(context.Background(), "SELECT comprar_tienda($1, $2)", itemID, userID).Scan(&idExistencia)
	if err != nil {
		redirectWithFlash(w, r, next, "error", userMessage(err))
		return
	}

	redirectWithFlash(w, r, next, "success",
		fmt.Sprintf("You bought %s! It's now in your box.", pokemonNameOf(conn, idExistencia)))
}
