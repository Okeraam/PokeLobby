// Daily Shop.
package main

import (
	"context"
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

	loadSession(r, conn, &data)

	// articulos de la rotacion vigente (es la misma para todos)
	rows, err := conn.Query(
		context.Background(),
		`SELECT t.id_tienda, p.nombre_poke, t.precio, t.es_shiny,
		        COALESCE(CASE WHEN t.es_shiny THEN p.spriteshiny_url ELSE p.sprite_url END, ''),
		        t.stock
		   FROM tienda_diaria t
		   JOIN rotacion_tienda r ON r.id_rotacion = t.id_rotacion
		   JOIN pokemon p         ON p.id_pokemon = t.id_pokemon
		  WHERE now() >= r.fecha_inicio AND now() < r.fecha_fin
		  ORDER BY t.id_tienda`,
	)
	if err != nil {
		log.Println("error loading daily shop:", err)
		http.Error(w, "error loading the shop", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var item ShopItem
		if err := rows.Scan(&item.ID, &item.Name, &item.Price, &item.Shiny, &item.SpriteURL, &item.Stock); err != nil {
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

	render(w, "dailyshop.html", data)
}
