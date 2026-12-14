// Entrada para Vercel: cada peticion llega aqui (ver vercel.json) y la atiende
// el mismo sitio que corre en local. Las variables de entorno se configuran en
// el dashboard de Vercel, no hay .env.
package handler

import (
	"net/http"

	"pokelobby/app"
)

// vercel.json reescribe /<ruta> a /api/index?__path=<ruta>; aqui se recupera
// la ruta original para que el sitio vea /market, /profile, etc.
const pathParam = "__path"

func Handler(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	if q.Has(pathParam) {
		r.URL.Path = "/" + q.Get(pathParam)
		r.URL.RawPath = ""
		q.Del(pathParam)
		r.URL.RawQuery = q.Encode()
		r.RequestURI = r.URL.RequestURI()
	}
	app.Handler().ServeHTTP(w, r)
}
