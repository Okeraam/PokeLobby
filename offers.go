// Propuestas de intercambio: ofrecer un Pokemon a un trade y responder ofertas.
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5"
)

// pagina para elegir que Pokemon ofrecer a un trade (GET /trade/offer?id=N)
func tradeOfferPageHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r, "/trade")
	if !ok {
		return
	}
	listingID, ok := formInt(r, "id")
	if !ok {
		redirectWithFlash(w, r, "/trade", "error", "That trade doesn't exist.")
		return
	}

	data := PageData{Title: "PokeLobby - Make an offer"}

	conn, err := dbconection()
	if err != nil {
		log.Println("error connecting to the db:", err)
		http.Error(w, "could not connect to the database", http.StatusInternalServerError)
		return
	}
	defer conn.Close(context.Background())
	loadSession(w, r, conn, &data)

	var wantedID int
	var wantedShiny *bool
	var ownerID int
	t := &data.OfferTrade
	err = conn.QueryRow(
		context.Background(),
		`SELECT id_publicacion, id_existencia, nombre_poke, nombre_poke_pedido, publicador,
		        es_shiny, COALESCE(sprite, ''), id_poke_pedido, pedido_shiny, id_usuario_publicador
		   FROM v_publicaciones_activas
		  WHERE id_publicacion = $1 AND tipo = 'intercambio'`,
		listingID,
	).Scan(&t.ID, &t.PID, &t.Name, &t.Wanted, &t.Owner, &t.Shiny, &t.SpriteURL, &wantedID, &wantedShiny, &ownerID)
	if err == pgx.ErrNoRows {
		redirectWithFlash(w, r, "/trade", "error", "This trade is no longer available.")
		return
	}
	if err != nil {
		log.Println("error loading trade:", err)
		http.Error(w, "error loading the trade", http.StatusInternalServerError)
		return
	}
	if ownerID == userID {
		redirectWithFlash(w, r, "/trade", "error", "You can't make an offer on your own trade.")
		return
	}
	t.Wanted += shinySuffix(wantedShiny)

	// Pokemon propios que cumplen lo que pide el trade y que no se han ofrecido ya
	rows, err := conn.Query(
		context.Background(),
		`SELECT e.id_existencia, COALESCE(e.apodo, p.nombre_poke), COALESCE(p.total_stats, 0), e.es_shiny,
		        COALESCE(CASE WHEN e.es_shiny THEN p.spriteshiny_url ELSE p.sprite_url END, '')
		   FROM pokemon_existencia e
		   JOIN pokemon p ON p.id_pokemon = e.id_pokemon
		  WHERE e.id_usuario = $1
		    AND e.id_pokemon = $2
		    AND ($3::bool IS NULL OR e.es_shiny = $3::bool)
		    AND NOT EXISTS (SELECT 1 FROM propuesta_intercambio pr
		                     WHERE pr.id_publicacion = $4
		                       AND pr.id_existencia_ofrecida = e.id_existencia
		                       AND pr.estado = 'pendiente')
		  ORDER BY e.es_shiny DESC, e.fecha_obtencion`,
		userID, wantedID, wantedShiny, listingID,
	)
	if err != nil {
		log.Println("error loading offer candidates:", err)
		http.Error(w, "error loading your box", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var p PokeBox
		if err := rows.Scan(&p.PID, &p.Name, &p.TotalStats, &p.Shiny, &p.SpriteURL); err != nil {
			log.Println("error reading offer candidate:", err)
			http.Error(w, "error loading your box", http.StatusInternalServerError)
			return
		}
		data.OfferCandidates = append(data.OfferCandidates, p)
	}
	if err := rows.Err(); err != nil {
		log.Println("error reading offer candidates:", err)
		http.Error(w, "error loading your box", http.StatusInternalServerError)
		return
	}

	render(w, "tradeoffer.html", data)
}

// mandar la oferta (POST /trade/offer)
func tradeOfferHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		tradeOfferPageHandler(w, r)
		return
	}

	userID, ok := requireUser(w, r, "/trade")
	if !ok {
		return
	}
	listingID, ok1 := formInt(r, "id_publicacion")
	idExistencia, ok2 := formInt(r, "id_existencia")
	if !ok1 || !ok2 {
		redirectWithFlash(w, r, "/trade", "error", "Choose a Pokémon to offer.")
		return
	}
	back := fmt.Sprintf("/trade/offer?id=%d", listingID)

	conn, err := dbconection()
	if err != nil {
		log.Println("error connecting to the db:", err)
		http.Error(w, "could not connect to the database", http.StatusInternalServerError)
		return
	}
	defer conn.Close(context.Background())

	// el trigger valida que el trade siga activo, que el Pokemon sea tuyo
	// y que sea la especie (y shiny) que se pide
	_, err = conn.Exec(
		context.Background(),
		`INSERT INTO propuesta_intercambio (id_publicacion, id_existencia_ofrecida, id_usuario_ofertante)
		 VALUES ($1, $2, $3)`,
		listingID, idExistencia, userID,
	)
	if err != nil {
		redirectWithFlash(w, r, back, "error", userMessage(err))
		return
	}

	redirectWithFlash(w, r, "/offers", "success", "Offer sent! You'll see here if it gets accepted.")
}

// pagina con las ofertas recibidas y enviadas (GET /offers)
func offersHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r, "/")
	if !ok {
		return
	}

	data := PageData{Title: "PokeLobby - Offers"}

	conn, err := dbconection()
	if err != nil {
		log.Println("error connecting to the db:", err)
		http.Error(w, "could not connect to the database", http.StatusInternalServerError)
		return
	}
	defer conn.Close(context.Background())
	loadSession(w, r, conn, &data)

	// recibidas: propuestas pendientes a mis trades. User = quien ofrece
	data.ReceivedOffers, err = loadOffers(conn,
		`WHERE pu.id_usuario_publicador = $1 AND pr.estado = 'pendiente'`,
		"pr.id_usuario_ofertante", userID)
	if err != nil {
		log.Println("error loading received offers:", err)
		http.Error(w, "error loading the offers", http.StatusInternalServerError)
		return
	}

	// enviadas: las pendientes y las respondidas en la ultima semana. User = dueño del trade
	data.SentOffers, err = loadOffers(conn,
		`WHERE pr.id_usuario_ofertante = $1
		   AND (pr.estado = 'pendiente' OR pr.fecha_respuesta > now() - interval '7 days')`,
		"pu.id_usuario_publicador", userID)
	if err != nil {
		log.Println("error loading sent offers:", err)
		http.Error(w, "error loading the offers", http.StatusInternalServerError)
		return
	}

	render(w, "offers.html", data)
}

// consulta comun de las dos listas de ofertas
func loadOffers(conn *pgx.Conn, where, userColumn string, userID int) ([]Offer, error) {
	rows, err := conn.Query(
		context.Background(),
		`SELECT pr.id_propuesta, pr.estado::text,
		        p1.nombre_poke, e1.es_shiny,
		        COALESCE(CASE WHEN e1.es_shiny THEN p1.spriteshiny_url ELSE p1.sprite_url END, ''),
		        p2.nombre_poke, e2.es_shiny,
		        COALESCE(CASE WHEN e2.es_shiny THEN p2.spriteshiny_url ELSE p2.sprite_url END, ''),
		        COALESCE(p2.total_stats, 0),
		        u.nombre_usuario
		   FROM propuesta_intercambio pr
		   JOIN publicacion pu        ON pu.id_publicacion = pr.id_publicacion
		   JOIN pokemon_existencia e1 ON e1.id_existencia = pu.id_existencia
		   JOIN pokemon p1            ON p1.id_pokemon = e1.id_pokemon
		   JOIN pokemon_existencia e2 ON e2.id_existencia = pr.id_existencia_ofrecida
		   JOIN pokemon p2            ON p2.id_pokemon = e2.id_pokemon
		   JOIN usuario u             ON u.id_usuario = `+userColumn+`
		 `+where+`
		  ORDER BY pr.estado = 'pendiente' DESC, pr.fecha_propuesta DESC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var offers []Offer
	for rows.Next() {
		var o Offer
		if err := rows.Scan(&o.ID, &o.Status,
			&o.TradeName, &o.TradeShiny, &o.TradeSprite,
			&o.OfferedName, &o.OfferedShiny, &o.OfferedSprite, &o.OfferedStats,
			&o.User); err != nil {
			return nil, err
		}
		offers = append(offers, o)
	}
	return offers, rows.Err()
}

// aceptar una oferta recibida: se intercambian los dos Pokemon
func acceptOfferHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	userID, ok := requireUser(w, r, "/offers")
	if !ok {
		return
	}
	offerID, ok := formInt(r, "id_propuesta")
	if !ok {
		redirectWithFlash(w, r, "/offers", "error", "That offer doesn't exist.")
		return
	}

	conn, err := dbconection()
	if err != nil {
		log.Println("error connecting to the db:", err)
		http.Error(w, "could not connect to the database", http.StatusInternalServerError)
		return
	}
	defer conn.Close(context.Background())

	// la funcion valida que seas el dueño del trade y que todo siga vigente
	if _, err := conn.Exec(context.Background(), "SELECT aceptar_propuesta($1, $2)", offerID, userID); err != nil {
		redirectWithFlash(w, r, "/offers", "error", userMessage(err))
		return
	}

	var received string
	conn.QueryRow(
		context.Background(),
		`SELECT p.nombre_poke FROM propuesta_intercambio pr
		   JOIN pokemon_existencia e ON e.id_existencia = pr.id_existencia_ofrecida
		   JOIN pokemon p ON p.id_pokemon = e.id_pokemon
		  WHERE pr.id_propuesta = $1`,
		offerID,
	).Scan(&received)

	redirectWithFlash(w, r, "/offers", "success", fmt.Sprintf("Trade complete! %s is now in your box.", received))
}

// rechazar una oferta recibida
func rejectOfferHandler(w http.ResponseWriter, r *http.Request) {
	answerOffer(w, r,
		// solo el dueño del trade puede rechazar
		`UPDATE propuesta_intercambio SET estado = 'rechazada', fecha_respuesta = now()
		  WHERE id_propuesta = $1 AND estado = 'pendiente'
		    AND id_publicacion IN (SELECT id_publicacion FROM publicacion WHERE id_usuario_publicador = $2)`,
		"Offer rejected.")
}

// retirar una oferta que yo mande
func cancelOfferHandler(w http.ResponseWriter, r *http.Request) {
	answerOffer(w, r,
		`UPDATE propuesta_intercambio SET estado = 'cancelada', fecha_respuesta = now()
		  WHERE id_propuesta = $1 AND id_usuario_ofertante = $2 AND estado = 'pendiente'`,
		"Offer withdrawn.")
}

// comun a rechazar y retirar: actualiza la propuesta si sigue pendiente
func answerOffer(w http.ResponseWriter, r *http.Request, query, successMsg string) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	userID, ok := requireUser(w, r, "/offers")
	if !ok {
		return
	}
	offerID, ok := formInt(r, "id_propuesta")
	if !ok {
		redirectWithFlash(w, r, "/offers", "error", "That offer doesn't exist.")
		return
	}

	conn, err := dbconection()
	if err != nil {
		log.Println("error connecting to the db:", err)
		http.Error(w, "could not connect to the database", http.StatusInternalServerError)
		return
	}
	defer conn.Close(context.Background())

	tag, err := conn.Exec(context.Background(), query, offerID, userID)
	if err != nil {
		redirectWithFlash(w, r, "/offers", "error", userMessage(err))
		return
	}
	// no se actualizo nada: ya fue respondida o no es tuya
	if tag.RowsAffected() == 0 {
		redirectWithFlash(w, r, "/offers", "error", "You can't change that offer (it was already answered or isn't yours).")
		return
	}
	redirectWithFlash(w, r, "/offers", "success", successMsg)
}
