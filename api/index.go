// Entrada para Vercel: cada peticion llega aqui (ver vercel.json) y la atiende
// el mismo sitio que corre en local. Las variables de entorno se configuran en
// el dashboard de Vercel, no hay .env.
package handler

import (
	"net/http"

	"pokelobby/app"
)

func Handler(w http.ResponseWriter, r *http.Request) {
	app.Handler().ServeHTTP(w, r)
}
