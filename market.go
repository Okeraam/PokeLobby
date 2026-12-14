// Paginas de Market (ventas) y Trade (intercambios).
package main

import (
	"context"
	"log"
	"net/http"
	"strconv"
	"strings"
)

func marketHandler(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	data := PageData{
		Title: "PokeLobby - Market",

		FilterName:     q.Get("pokemon"),
		FilterMinPrice: q.Get("min_price"),
		FilterMaxPrice: q.Get("max_price"),
		FilterShiny:    q.Get("shiny"),
	}

	conn, err := dbconection()
	if err != nil {
		log.Println("error connecting to the db:", err)
		http.Error(w, "could not connect to the database", http.StatusInternalServerError)
		return
	}
	defer conn.Close(context.Background())

	loadSession(w, r, conn, &data)

	// los filtros vacios (o invalidos) llegan como NULL y no filtran nada
	rows, err := conn.Query(
		context.Background(),
		`SELECT id_publicacion, id_existencia, nombre_poke, precio, publicador, es_shiny, COALESCE(sprite, '')
		   FROM v_publicaciones_activas
		  WHERE tipo = 'venta'
		    AND ($1::text IS NULL OR nombre_poke ILIKE '%' || $1::text || '%')
		    AND ($2::int  IS NULL OR precio >= $2::int)
		    AND ($3::int  IS NULL OR precio <= $3::int)
		    AND ($4::bool IS NULL OR es_shiny = $4::bool)
		  ORDER BY fecha_publi DESC`,
		optText(data.FilterName), optInt(data.FilterMinPrice), optInt(data.FilterMaxPrice), optShiny(data.FilterShiny),
	)
	if err != nil {
		log.Println("error loading listings:", err)
		http.Error(w, "error loading the market", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var l MarketListing
		if err := rows.Scan(&l.ID, &l.PID, &l.Name, &l.Price, &l.Owner, &l.Shiny, &l.SpriteURL); err != nil {
			log.Println("error reading listing:", err)
			http.Error(w, "error loading the market", http.StatusInternalServerError)
			return
		}
		data.Listings = append(data.Listings, l)
	}
	if err := rows.Err(); err != nil {
		log.Println("error reading listings:", err)
		http.Error(w, "error loading the market", http.StatusInternalServerError)
		return
	}

	render(w, "market.html", data)
}

func tradeHandler(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	data := PageData{
		Title: "PokeLobby - Trade",

		TradeFilterName:   q.Get("pokemon"),
		TradeFilterWanted: q.Get("wanted"),
		TradeFilterShiny:  q.Get("shiny"),
	}

	conn, err := dbconection()
	if err != nil {
		log.Println("error connecting to the db:", err)
		http.Error(w, "could not connect to the database", http.StatusInternalServerError)
		return
	}
	defer conn.Close(context.Background())

	loadSession(w, r, conn, &data)

	rows, err := conn.Query(
		context.Background(),
		`SELECT id_publicacion, id_existencia, nombre_poke, nombre_poke_pedido, pedido_shiny,
		        publicador, es_shiny, COALESCE(sprite, '')
		   FROM v_publicaciones_activas
		  WHERE tipo = 'intercambio'
		    AND ($1::text IS NULL OR nombre_poke ILIKE '%' || $1::text || '%')
		    AND ($2::text IS NULL OR nombre_poke_pedido ILIKE '%' || $2::text || '%')
		    AND ($3::bool IS NULL OR es_shiny = $3::bool)
		  ORDER BY fecha_publi DESC`,
		optText(data.TradeFilterName), optText(data.TradeFilterWanted), optShiny(data.TradeFilterShiny),
	)
	if err != nil {
		log.Println("error loading trades:", err)
		http.Error(w, "error loading the trades", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var t TradeListing
		var wantedShiny *bool
		if err := rows.Scan(&t.ID, &t.PID, &t.Name, &t.Wanted, &wantedShiny, &t.Owner, &t.Shiny, &t.SpriteURL); err != nil {
			log.Println("error reading trade:", err)
			http.Error(w, "error loading the trades", http.StatusInternalServerError)
			return
		}
		t.Wanted += shinySuffix(wantedShiny)
		data.Trades = append(data.Trades, t)
	}
	if err := rows.Err(); err != nil {
		log.Println("error reading trades:", err)
		http.Error(w, "error loading the trades", http.StatusInternalServerError)
		return
	}

	render(w, "trade.html", data)
}

// texto que se agrega al Pokemon pedido segun pedido_shiny (NULL = da igual)
func shinySuffix(wantedShiny *bool) string {
	if wantedShiny == nil {
		return ""
	}
	if *wantedShiny {
		return " (shiny)"
	}
	return " (no shiny)"
}

// helpers para los filtros: un valor vacio o invalido se vuelve nil (NULL)
func optText(v string) *string {
	v = strings.TrimSpace(v)
	if v == "" {
		return nil
	}
	return &v
}

func optInt(v string) *int {
	n, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil {
		return nil
	}
	return &n
}

func optShiny(v string) *bool {
	var b bool
	switch v {
	case "yes":
		b = true
	case "no":
		b = false
	default:
		return nil
	}
	return &b
}
