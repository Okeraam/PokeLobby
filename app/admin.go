// Panel de administrador: monedas de los jugadores, generar Pokemon y quitar publicaciones.
// Cada accion pasa por una funcion admin_* de la base, que vuelve a revisar que sea admin.
package app

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
)

const (
	maxAdminCoins    = 1_000_000 // por movimiento, para no pasarse del integer de la base
	maxAdminGenerate = 10
)

// para paginas y acciones de admin. A quien no es admin se le responde 404,
// asi ni siquiera sabe que la pagina existe.
func requireAdmin(w http.ResponseWriter, r *http.Request) (int, bool) {
	userID, ok := sessionUserID(r)
	if !ok {
		http.NotFound(w, r)
		return 0, false
	}
	var isAdmin bool
	err := db.QueryRow(context.Background(), "SELECT es_admin FROM usuario WHERE id_usuario = $1", userID).Scan(&isAdmin)
	if err != nil || !isAdmin {
		if err != nil && err != pgx.ErrNoRows {
			log.Println("error checking admin:", err)
		}
		http.NotFound(w, r)
		return 0, false
	}
	return userID, true
}

// id y nombre exacto de un jugador (sin importar mayusculas)
func lookupUser(name string) (int, string, error) {
	var id int
	var exact string
	err := db.QueryRow(
		context.Background(),
		"SELECT id_usuario, nombre_usuario FROM usuario WHERE lower(nombre_usuario) = lower($1)",
		name,
	).Scan(&id, &exact)
	return id, exact, err
}

func adminHandler(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireAdmin(w, r); !ok {
		return
	}

	data := PageData{Title: "PokeLobby - Admin"}
	loadSession(w, r, &data)

	users, err := db.Query(
		context.Background(),
		`SELECT u.nombre_usuario, u.monedas, u.es_admin,
		        (SELECT count(*) FROM pokemon_existencia e WHERE e.id_usuario = u.id_usuario AND NOT e.liberado)
		   FROM usuario u
		  ORDER BY lower(u.nombre_usuario)`,
	)
	if err != nil {
		log.Println("error loading users:", err)
		http.Error(w, "error loading the admin panel", http.StatusInternalServerError)
		return
	}
	data.AdminUsers, err = pgx.CollectRows(users, func(row pgx.CollectableRow) (AdminUser, error) {
		var u AdminUser
		err := row.Scan(&u.Name, &u.Coins, &u.IsAdmin, &u.Pokemon)
		return u, err
	})
	if err != nil {
		log.Println("error reading users:", err)
		http.Error(w, "error loading the admin panel", http.StatusInternalServerError)
		return
	}

	listings, err := db.Query(
		context.Background(),
		`SELECT id_publicacion, tipo::text, nombre_poke, es_shiny, COALESCE(precio, 0),
		        COALESCE(nombre_poke_pedido, ''), pedido_shiny, publicador
		   FROM v_publicaciones_activas
		  ORDER BY fecha_publi DESC`,
	)
	if err != nil {
		log.Println("error loading listings:", err)
		http.Error(w, "error loading the admin panel", http.StatusInternalServerError)
		return
	}
	data.AdminListings, err = pgx.CollectRows(listings, func(row pgx.CollectableRow) (AdminListing, error) {
		var l AdminListing
		var wantedShiny *bool
		err := row.Scan(&l.ID, &l.Type, &l.Name, &l.Shiny, &l.Price, &l.Wanted, &wantedShiny, &l.Owner)
		if l.Wanted != "" {
			l.Wanted += shinySuffix(wantedShiny)
		}
		return l, err
	})
	if err != nil {
		log.Println("error reading listings:", err)
		http.Error(w, "error loading the admin panel", http.StatusInternalServerError)
		return
	}

	names, err := db.Query(context.Background(), "SELECT nombre_poke FROM pokemon ORDER BY nombre_poke")
	if err != nil {
		log.Println("error loading pokemon names:", err)
	} else if data.PokemonNames, err = pgx.CollectRows(names, pgx.RowTo[string]); err != nil {
		log.Println("error reading pokemon names:", err)
	}

	render(w, "admin.html", data)
}

// dar (cantidad > 0) o quitar (cantidad < 0) monedas a un jugador, o dar a todos
func adminCoinsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	adminID, ok := requireAdmin(w, r)
	if !ok {
		return
	}
	const next = "/admin"

	amount, ok := formInt(r, "amount")
	if !ok || amount == 0 {
		redirectWithFlash(w, r, next, "error", "Enter an amount (negative to take coins away).")
		return
	}
	if amount > maxAdminCoins || amount < -maxAdminCoins {
		redirectWithFlash(w, r, next, "error", fmt.Sprintf("The amount must be between -%d and %d.", maxAdminCoins, maxAdminCoins))
		return
	}

	if r.FormValue("everyone") == "on" {
		if amount < 0 {
			redirectWithFlash(w, r, next, "error", "You can only give coins to everyone, not take them away.")
			return
		}
		// una sola sentencia: o reciben todos o nadie
		var count int
		err := db.QueryRow(
			context.Background(),
			"SELECT count(s) FROM (SELECT admin_ajustar_monedas($1, id_usuario::int, $2) AS s FROM usuario) t",
			adminID, amount,
		).Scan(&count)
		if err != nil {
			redirectWithFlash(w, r, next, "error", userMessage(err))
			return
		}
		redirectWithFlash(w, r, next, "success", fmt.Sprintf("Gave %d pc to all %d players.", amount, count))
		return
	}

	name := strings.TrimSpace(r.FormValue("user"))
	if name == "" {
		redirectWithFlash(w, r, next, "error", "Write the player's username.")
		return
	}
	userID, exact, err := lookupUser(name)
	if err == pgx.ErrNoRows {
		redirectWithFlash(w, r, next, "error", fmt.Sprintf("There is no player called %q.", name))
		return
	}
	if err != nil {
		redirectWithFlash(w, r, next, "error", userMessage(err))
		return
	}

	var balance int
	err = db.QueryRow(context.Background(), "SELECT admin_ajustar_monedas($1, $2, $3)", adminID, userID, amount).Scan(&balance)
	if err != nil {
		redirectWithFlash(w, r, next, "error", userMessage(err))
		return
	}

	msg := fmt.Sprintf("Gave %d pc to %s.", amount, exact)
	if amount < 0 {
		msg = fmt.Sprintf("Took %d pc from %s.", -amount, exact)
	}
	redirectWithFlash(w, r, next, "success", fmt.Sprintf("%s New balance: %d pc.", msg, balance))
}

// crear Pokemon nuevos en la caja de un jugador; si son para el admin,
// se pueden poner a la venta en el Market en el mismo paso
func adminGenerateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	adminID, ok := requireAdmin(w, r)
	if !ok {
		return
	}
	const next = "/admin"

	species := strings.TrimSpace(r.FormValue("pokemon"))
	if species == "" {
		redirectWithFlash(w, r, next, "error", "Write the Pokémon to generate.")
		return
	}
	shiny := r.FormValue("shiny") == "on"

	quantity := 1
	if strings.TrimSpace(r.FormValue("quantity")) != "" {
		if quantity, ok = formInt(r, "quantity"); !ok || quantity < 1 || quantity > maxAdminGenerate {
			redirectWithFlash(w, r, next, "error", fmt.Sprintf("You can generate 1 to %d at a time.", maxAdminGenerate))
			return
		}
	}

	price := 0 // 0 = no se publica
	if strings.TrimSpace(r.FormValue("price")) != "" {
		if price, ok = formInt(r, "price"); !ok || price <= 0 || price > maxAdminCoins {
			redirectWithFlash(w, r, next, "error", fmt.Sprintf("The price must be between 1 and %d.", maxAdminCoins))
			return
		}
	}

	var speciesID int
	var speciesName string
	err := db.QueryRow(
		context.Background(),
		"SELECT id_pokemon, nombre_poke FROM pokemon WHERE lower(nombre_poke) = lower($1)",
		species,
	).Scan(&speciesID, &speciesName)
	if err == pgx.ErrNoRows {
		redirectWithFlash(w, r, next, "error", fmt.Sprintf("There is no Pokémon called %q.", species))
		return
	}
	if err != nil {
		redirectWithFlash(w, r, next, "error", userMessage(err))
		return
	}

	// sin destinatario, va a la caja del admin
	recipientID, recipient := adminID, ""
	if name := strings.TrimSpace(r.FormValue("user")); name != "" {
		recipientID, recipient, err = lookupUser(name)
		if err == pgx.ErrNoRows {
			redirectWithFlash(w, r, next, "error", fmt.Sprintf("There is no player called %q.", name))
			return
		}
		if err != nil {
			redirectWithFlash(w, r, next, "error", userMessage(err))
			return
		}
	}
	if price > 0 && recipientID != adminID {
		redirectWithFlash(w, r, next, "error", "Only Pokémon generated for your own box can be listed on the market.")
		return
	}

	// todos o ninguno: si la caja se llena a medias, no se crea nada
	tx, err := db.Begin(context.Background())
	if err != nil {
		redirectWithFlash(w, r, next, "error", userMessage(err))
		return
	}
	defer tx.Rollback(context.Background())

	for i := 0; i < quantity; i++ {
		var idExistencia int
		err = tx.QueryRow(
			context.Background(),
			"SELECT admin_generar_pokemon($1, $2, $3, $4)",
			adminID, recipientID, speciesID, shiny,
		).Scan(&idExistencia)
		if err != nil {
			redirectWithFlash(w, r, next, "error", userMessage(err))
			return
		}
		if price > 0 {
			_, err = tx.Exec(
				context.Background(),
				`INSERT INTO publicacion (id_existencia, id_usuario_publicador, tipo, precio)
				 VALUES ($1, $2, 'venta', $3)`,
				idExistencia, adminID, price,
			)
			if err != nil {
				redirectWithFlash(w, r, next, "error", userMessage(err))
				return
			}
		}
	}
	if err := tx.Commit(context.Background()); err != nil {
		redirectWithFlash(w, r, next, "error", userMessage(err))
		return
	}

	what := fmt.Sprintf("%d× %s", quantity, speciesName)
	if shiny {
		what += " (shiny)"
	}
	msg := "Generated " + what + " in your box."
	if recipient != "" && recipientID != adminID {
		msg = "Generated " + what + " for " + recipient + "."
	}
	if price > 0 {
		msg = fmt.Sprintf("Generated %s and listed them on the market for %d pc each.", what, price)
	}
	redirectWithFlash(w, r, next, "success", msg)
}

// quitar del mercado cualquier publicacion (venta o trade)
func adminRemoveListingHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	adminID, ok := requireAdmin(w, r)
	if !ok {
		return
	}
	next := r.FormValue("next")
	if next == "" {
		next = "/admin"
	}

	listingID, ok := formInt(r, "id_publicacion")
	if !ok {
		redirectWithFlash(w, r, next, "error", "That listing doesn't exist.")
		return
	}

	_, err := db.Exec(context.Background(), "SELECT admin_cancelar_publicacion($1, $2)", adminID, listingID)
	if err != nil {
		redirectWithFlash(w, r, next, "error", userMessage(err))
		return
	}
	redirectWithFlash(w, r, next, "success", "Listing removed.")
}
