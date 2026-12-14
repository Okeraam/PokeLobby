// Punto de entrada: carga el .env y registra las rutas.
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

// templates/, static/, resources/, uploads/ y el .env estan en la raiz del proyecto.
// Si se corre desde la carpeta main/ (por ejemplo `cd main; go run .`), sube un nivel.
// Es una variable de paquete para que corra antes que el init() que lee las plantillas.
var _ = moveToProjectRoot()

func moveToProjectRoot() bool {
	if _, err := os.Stat("templates"); err == nil {
		return true
	}
	if _, err := os.Stat("../templates"); err == nil {
		return os.Chdir("..") == nil
	}
	return false
}

func main() {
	err := godotenv.Load()

	if err != nil {
		log.Fatal(".env file didn't load")
	}

	// si la base no responde al arrancar, el servidor sigue: el pool reintenta en cada consulta
	if err := openDB(); err != nil {
		log.Println("warning: could not connect to the database:", err)
	}
	defer db.Close()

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
	mux.HandleFunc("/admin", adminHandler)
	mux.HandleFunc("/admin/coins", adminCoinsHandler)
	mux.HandleFunc("/admin/generate", adminGenerateHandler)
	mux.HandleFunc("/admin/listing/remove", adminRemoveListingHandler)

	log.Println("PokeLobby corriendo en http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))

}
