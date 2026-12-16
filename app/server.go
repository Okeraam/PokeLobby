// Rutas del sitio. Handler() lo usan tanto el servidor local (main/) como Vercel (api/).
package app

import (
	"io/fs"
	"log"
	"net/http"
	"strings"
	"sync"

	"pokelobby/web"
)

var (
	handlerOnce sync.Once
	handler     http.Handler
)

// Handler arma las rutas y abre el pool de la base la primera vez que se llama.
// Las variables de entorno (DB_*, SUPABASE_*) ya tienen que estar cargadas.
func Handler() http.Handler {
	handlerOnce.Do(func() {
		// si la base no responde al arrancar, el servidor sigue: el pool reintenta en cada consulta
		if err := openDB(); err != nil {
			log.Println("warning: could not connect to the database:", err)
		}
		handler = routes()
	})
	return handler
}

// Close cierra el pool de la base (solo hace falta en el servidor local)
func Close() {
	if db != nil {
		db.Close()
	}
}

func routes() http.Handler {
	mux := http.NewServeMux()

	// CSS, JS e imagenes van dentro del ejecutable (ver web/embed.go)
	for _, dir := range []string{"static", "resources"} {
		sub, err := fs.Sub(web.Files, dir)
		if err != nil {
			log.Fatal(err)
		}
		mux.Handle("/"+dir+"/", http.StripPrefix("/"+dir+"/", noDirListing(http.FileServerFS(sub))))
	}

	mux.HandleFunc("/", indexHandler)
	mux.HandleFunc("/profile", profileHandler)
	mux.HandleFunc("/profile/photo", profilePhotoHandler)
	mux.HandleFunc("/market", marketHandler)
	mux.HandleFunc("/market/buy", marketBuyHandler)
	mux.HandleFunc("/market/sell", sellHandler)
	mux.HandleFunc("/listing/cancel", cancelListingHandler)
	mux.HandleFunc("/pokemon/release", releaseHandler)
	mux.HandleFunc("/trade", tradeHandler)
	mux.HandleFunc("/trade/publish", tradePublishHandler)
	mux.HandleFunc("/trade/offer", tradeOfferHandler)
	mux.HandleFunc("/offers", offersHandler)
	mux.HandleFunc("/offers/accept", acceptOfferHandler)
	mux.HandleFunc("/offers/reject", rejectOfferHandler)
	mux.HandleFunc("/offers/cancel", cancelOfferHandler)
	mux.HandleFunc("/dailyshop", dailyHandler)
	mux.HandleFunc("/dailyshop/buy", shopBuyHandler)
	mux.HandleFunc("/ranking", rankingHandler)
	mux.HandleFunc("/login", loginHandler)
	mux.HandleFunc("/register", registerHandler)
	mux.HandleFunc("/logout", logoutHandler)
	mux.HandleFunc("/claim", claimHandler)
	mux.HandleFunc("/admin", adminHandler)
	mux.HandleFunc("/admin/coins", adminCoinsHandler)
	mux.HandleFunc("/admin/generate", adminGenerateHandler)
	mux.HandleFunc("/admin/listing/remove", adminRemoveListingHandler)

	return mux
}

// sirve archivos sin mostrar el listado de la carpeta
func noDirListing(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// despues de StripPrefix, la raiz ("/static/") llega como ""
		if r.URL.Path == "" || strings.HasSuffix(r.URL.Path, "/") {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		h.ServeHTTP(w, r)
	})
}

// en Vercel el HTTPS lo termina el proxy, que avisa con X-Forwarded-Proto
func isHTTPS(r *http.Request) bool {
	return r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https"
}
