// Ranking de jugadores por el valor total de su caja.
package app

import (
	"context"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5"
)

// El valor de cada Pokemon lo calcula fn_valor_pokemon en la base (la formula
// de la Daily Shop sin la variacion diaria). Los admins no salen: pueden
// generarse Pokemon gratis. RANK() da el mismo puesto a los empates (1, 1, 3).
const rankingQuery = `
WITH valores AS (
  SELECT e.id_usuario, e.es_shiny, p.nombre_poke,
         CASE WHEN e.es_shiny THEN p.spriteshiny_url ELSE p.sprite_url END AS sprite,
         fn_valor_pokemon(p.total_stats, e.es_shiny) AS valor
    FROM pokemon_existencia e
    JOIN pokemon p ON p.id_pokemon = e.id_pokemon
   WHERE NOT e.liberado
),
totales AS (
  SELECT id_usuario, sum(valor) AS total, count(*) AS cantidad
    FROM valores
   GROUP BY id_usuario
),
mejor AS (
  SELECT DISTINCT ON (id_usuario) id_usuario, nombre_poke, es_shiny, sprite, valor
    FROM valores
   ORDER BY id_usuario, valor DESC, nombre_poke
)
SELECT RANK() OVER (ORDER BY COALESCE(t.total, 0) DESC),
       u.nombre_usuario, COALESCE(u.pfp_usuario, ''),
       COALESCE(t.total, 0), COALESCE(t.cantidad, 0),
       COALESCE(m.nombre_poke, ''), COALESCE(m.es_shiny, false),
       COALESCE(m.sprite, ''), COALESCE(m.valor, 0)
  FROM usuario u
  LEFT JOIN totales t ON t.id_usuario = u.id_usuario
  LEFT JOIN mejor m   ON m.id_usuario = u.id_usuario
 WHERE NOT u.es_admin
 ORDER BY COALESCE(t.total, 0) DESC, COALESCE(t.cantidad, 0) DESC, lower(u.nombre_usuario)`

func rankingHandler(w http.ResponseWriter, r *http.Request) {
	data := PageData{Title: "PokeLobby - Ranking"}
	loadSession(w, r, &data)

	rows, err := db.Query(context.Background(), rankingQuery)
	if err != nil {
		log.Println("error loading ranking:", err)
		http.Error(w, "error loading the ranking", http.StatusInternalServerError)
		return
	}
	data.Ranking, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (RankingEntry, error) {
		var e RankingEntry
		err := row.Scan(&e.Rank, &e.Name, &e.PhotoURL, &e.Value, &e.Pokemon,
			&e.BestName, &e.BestShiny, &e.BestSprite, &e.BestValue)
		return e, err
	})
	if err != nil {
		log.Println("error reading ranking:", err)
		http.Error(w, "error loading the ranking", http.StatusInternalServerError)
		return
	}

	render(w, "ranking.html", data)
}
