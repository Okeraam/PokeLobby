// Perfil de usuario y su caja de Pokemon.
package main

import (
	"context"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5"
)

func profileHandler(w http.ResponseWriter, r *http.Request) {
	username := r.URL.Query().Get("user")

	data := PageData{}

	conn, err := dbconection()
	if err != nil {
		log.Println("error connecting to the db:", err)
		http.Error(w, "could not connect to the database", http.StatusInternalServerError)
		return
	}
	defer conn.Close(context.Background())
	loadSession(r, conn, &data)

	// sin ?user= se muestra la caja propia
	if username == "" && data.LoggedIn {
		username = data.Username
	}
	data.Title = "PokeLobby - " + username
	data.ProfileUsername = username

	if username == "" {
		render(w, "profile.html", data)
		return
	}

	var userID int
	var pfp *string
	err = conn.QueryRow(
		context.Background(),
		"SELECT id_usuario, nombre_usuario, pfp_usuario FROM usuario WHERE nombre_usuario = $1",
		username,
	).Scan(&userID, &data.ProfileUsername, &pfp)
	if err == pgx.ErrNoRows {
		render(w, "profile.html", data)
		return
	}
	if err != nil {
		log.Println("error loading user:", err)
		http.Error(w, "error loading the profile", http.StatusInternalServerError)
		return
	}
	data.ProfileFound = true
	if pfp != nil {
		data.ProfilePhotoURL = *pfp
	}
	if sessionID, ok := sessionUserID(r); ok && sessionID == userID {
		data.IsOwnProfile = true
		data.PhotoError = photoErrors[r.URL.Query().Get("photo_error")]
	}

	// cada usuario tiene una sola caja (la Caja 1)
	var capacity int
	err = conn.QueryRow(
		context.Background(),
		"SELECT capacidad FROM caja WHERE id_usuario = $1 ORDER BY numero LIMIT 1",
		userID,
	).Scan(&capacity)
	if err != nil && err != pgx.ErrNoRows {
		log.Println("error loading box:", err)
		http.Error(w, "error loading the box", http.StatusInternalServerError)
		return
	}

	rows, err := conn.Query(
		context.Background(),
		`SELECT e.id_existencia,
		        COALESCE(e.apodo, p.nombre_poke),
		        COALESCE(p.total_stats, 0),
		        e.es_shiny,
		        COALESCE(CASE WHEN e.es_shiny THEN p.spriteshiny_url ELSE p.sprite_url END, ''),
		        COALESCE(p.boxsprite_url, '')
		   FROM pokemon_existencia e
		   JOIN pokemon p ON p.id_pokemon = e.id_pokemon
		   JOIN caja c    ON c.id_caja = e.id_caja
		  WHERE e.id_usuario = $1
		  ORDER BY c.numero, e.fecha_obtencion, e.id_existencia`,
		userID,
	)
	if err != nil {
		log.Println("error loading box pokemon:", err)
		http.Error(w, "error loading the box", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var p PokeBox
		if err := rows.Scan(&p.PID, &p.Name, &p.TotalStats, &p.Shiny, &p.SpriteURL, &p.BoxSpriteURL); err != nil {
			log.Println("error reading box pokemon:", err)
			http.Error(w, "error loading the box", http.StatusInternalServerError)
			return
		}
		data.Box = append(data.Box, p)
	}
	if err := rows.Err(); err != nil {
		log.Println("error reading box pokemon:", err)
		http.Error(w, "error loading the box", http.StatusInternalServerError)
		return
	}

	// los espacios que sobran se pintan vacios
	if capacity > len(data.Box) {
		data.EmptySlots = capacity - len(data.Box)
	}

	render(w, "profile.html", data)
}
