// Servidor local: carga el .env y levanta el sitio en http://localhost:8080.
// En Vercel no se usa este archivo; la entrada alla es api/index.go.
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"

	"pokelobby/app"
)

func main() {
	// el .env esta en la raiz; tambien se encuentra si se corre desde main/
	if err := godotenv.Load(".env"); err != nil {
		if err := godotenv.Load("../.env"); err != nil {
			log.Fatal(".env file didn't load")
		}
	}

	handler := app.Handler()
	defer app.Close()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Println("PokeLobby corriendo en http://localhost:" + port)
	log.Fatal(http.ListenAndServe(":"+port, handler))
}
