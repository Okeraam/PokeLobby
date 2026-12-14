// Punto de entrada: carga el .env y registra las rutas.
package main

import (
	"log"
	"net/http"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()

	if err != nil {
		log.Fatal(".env file didn't load")
	}

	mux := http.NewServeMux()

	staticFS := http.FileServer(http.Dir("static"))
	mux.Handle("/static/", http.StripPrefix("/static/", staticFS))

	resourcesFS := http.FileServer(http.Dir("resources"))
	mux.Handle("/resources/", http.StripPrefix("/resources/", resourcesFS))

	uploadsFS := http.FileServer(http.Dir("uploads"))
	mux.Handle("/uploads/", http.StripPrefix("/uploads/", noDirListing(uploadsFS)))

	mux.HandleFunc("/", indexHandler)
	mux.HandleFunc("/profile", profileHandler)
	mux.HandleFunc("/profile/photo", profilePhotoHandler)
	mux.HandleFunc("/market", marketHandler)
	mux.HandleFunc("/market/buy", marketBuyHandler)
	mux.HandleFunc("/market/sell", sellHandler)
	mux.HandleFunc("/listing/cancel", cancelListingHandler)
	mux.HandleFunc("/trade", tradeHandler)
	mux.HandleFunc("/trade/publish", tradePublishHandler)
	mux.HandleFunc("/trade/offer", tradeOfferHandler)
	mux.HandleFunc("/offers", offersHandler)
	mux.HandleFunc("/offers/accept", acceptOfferHandler)
	mux.HandleFunc("/offers/reject", rejectOfferHandler)
	mux.HandleFunc("/offers/cancel", cancelOfferHandler)
	mux.HandleFunc("/dailyshop", dailyHandler)
	mux.HandleFunc("/dailyshop/buy", shopBuyHandler)
	mux.HandleFunc("/login", loginHandler)
	mux.HandleFunc("/register", registerHandler)
	mux.HandleFunc("/logout", logoutHandler)
	mux.HandleFunc("/claim", claimHandler)

	log.Println("PokeLobby corriendo en http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))

}
