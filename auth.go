// Login, registro y logout.
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

func loginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}

	username := r.FormValue("username")
	password := r.FormValue("password")

	man, err := dbconection()
	if err != nil {
		log.Println("error connecting to the db:", err)
		http.Error(w, "could not connect to the database", http.StatusInternalServerError)
		return
	}
	defer man.Close(context.Background())

	userID, ok := verifyCred(username, password, man)
	if !ok {
		render(w, "index.html", PageData{Title: "PokeLobby"})
		fmt.Printf("Error")
		return
	}

	if err := startSession(w, userID); err != nil {
		log.Println("error starting session:", err)
		http.Error(w, "could not log in", http.StatusInternalServerError)
		return
	}
	fmt.Printf("Succesful")
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func registerHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	username := r.FormValue("username")
	password := r.FormValue("password")

	if username == "" || password == "" || password != r.FormValue("confirm_password") {
		render(w, "index.html", PageData{Title: "PokeLobby"})
		fmt.Printf("Error")
		return
	}

	man, err := dbconection()
	if err != nil {
		log.Println("error connecting to the db:", err)
		http.Error(w, "could not connect to the database", http.StatusInternalServerError)
		return
	}
	defer man.Close(context.Background())

	userID, ok := registerUser(username, password, man)
	if !ok {
		render(w, "index.html", PageData{Title: "PokeLobby"})
		fmt.Printf("Error")
		return
	}

	if err := startSession(w, userID); err != nil {
		log.Println("error starting session:", err)
		http.Error(w, "could not log in", http.StatusInternalServerError)
		return
	}
	fmt.Printf("Succesful")
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func logoutHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	endSession(w, r)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func verifyCred(username string, password string, conn *pgx.Conn) (int, bool) {
	var userID int
	var storedHash string
	err := conn.QueryRow(
		context.Background(),
		"SELECT id_usuario, pswd_usuario FROM usuario WHERE nombre_usuario = $1",
		username,
	).Scan(&userID, &storedHash)

	if err != nil {
		if err != pgx.ErrNoRows {
			log.Println("error:", err)
		}
		return 0, false
	}
	err = bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(password))
	return userID, err == nil
}

func registerUser(username string, password string, conn *pgx.Conn) (int, bool) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Println("error generating the hash:", err)
		return 0, false
	}

	var userID int
	err = conn.QueryRow(
		context.Background(),
		"INSERT INTO usuario (nombre_usuario, pswd_usuario) VALUES ($1, $2) RETURNING id_usuario",
		username, string(hashed),
	).Scan(&userID)
	if err != nil {
		log.Println("error insertando usuario:", err)
		return 0, false
	}

	return userID, true
}
