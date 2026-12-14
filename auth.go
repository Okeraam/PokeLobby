// Login, registro y logout.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

var reUsername = regexp.MustCompile(`^[A-Za-z0-9_]{3,20}$`)

const (
	minPasswordLen = 6
	maxPasswordLen = 72 // bcrypt ignora lo que pase de 72 bytes
)

// pagina a la que se regresa despues de login/registro, sin los parametros del modal
func authNext(r *http.Request) string {
	return withAuthParams(safeNext(r.FormValue("next")), "", "")
}

// agrega (o quita, si mode es "") los parametros que vuelven a abrir el modal
func withAuthParams(next, mode, username string) string {
	u, err := url.Parse(next)
	if err != nil {
		return "/"
	}
	q := u.Query()
	q.Del("auth")
	q.Del("auth_user")
	if mode != "" {
		q.Set("auth", mode)
		if username != "" {
			q.Set("auth_user", username)
		}
	}
	u.RawQuery = q.Encode()
	return u.RequestURI()
}

// regresa a la pagina con el modal abierto y el error adentro
func authError(w http.ResponseWriter, r *http.Request, mode, username, msg string) {
	setFlash(w, "error", msg)
	http.Redirect(w, r, withAuthParams(authNext(r), mode, username), http.StatusSeeOther)
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}

	username := strings.TrimSpace(r.FormValue("username"))
	password := r.FormValue("password")
	if username == "" || password == "" {
		authError(w, r, "login", username, "Enter your username and password.")
		return
	}

	man, err := dbconection()
	if err != nil {
		log.Println("error connecting to the db:", err)
		authError(w, r, "login", username, "Could not connect to the server, please try again.")
		return
	}
	defer man.Close(context.Background())

	userID, name, err := verifyCred(username, password, man)
	if err != nil {
		authError(w, r, "login", username, err.Error())
		return
	}

	if err := startSession(w, userID); err != nil {
		log.Println("error starting session:", err)
		authError(w, r, "login", username, "Something went wrong, please try again.")
		return
	}
	redirectWithFlash(w, r, authNext(r), "success", "Welcome back, "+name+"!")
}

func registerHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	username := strings.TrimSpace(r.FormValue("username"))
	password := r.FormValue("password")

	if msg := validateRegister(username, password, r.FormValue("confirm_password")); msg != "" {
		authError(w, r, "register", username, msg)
		return
	}

	man, err := dbconection()
	if err != nil {
		log.Println("error connecting to the db:", err)
		authError(w, r, "register", username, "Could not connect to the server, please try again.")
		return
	}
	defer man.Close(context.Background())

	userID, err := registerUser(username, password, man)
	if err != nil {
		authError(w, r, "register", username, err.Error())
		return
	}

	if err := startSession(w, userID); err != nil {
		log.Println("error starting session:", err)
		authError(w, r, "register", username, "Something went wrong, please try again.")
		return
	}
	redirectWithFlash(w, r, authNext(r), "success", "Welcome to PokeLobby, "+username+"!")
}

// devuelve el mensaje de error del formulario de registro, o "" si todo esta bien
func validateRegister(username, password, confirm string) string {
	switch {
	case username == "" || password == "":
		return "Fill in every field."
	case !reUsername.MatchString(username):
		return "Usernames must be 3 to 20 characters: letters, numbers or _."
	case len(password) < minPasswordLen:
		return "The password must have at least 6 characters."
	case len(password) > maxPasswordLen:
		return "The password can't be longer than 72 characters."
	case password != confirm:
		return "The passwords don't match."
	}
	return ""
}

func logoutHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	endSession(w, r)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// el error que devuelve ya es el mensaje para el usuario
func verifyCred(username string, password string, conn *pgx.Conn) (int, string, error) {
	errWrong := errors.New("Wrong username or password.")

	var userID int
	var name, storedHash string
	err := conn.QueryRow(
		context.Background(),
		"SELECT id_usuario, nombre_usuario, pswd_usuario FROM usuario WHERE nombre_usuario = $1",
		username,
	).Scan(&userID, &name, &storedHash)
	if err == pgx.ErrNoRows {
		return 0, "", errWrong
	}
	if err != nil {
		log.Println("error loading user:", err)
		return 0, "", errors.New("Something went wrong, please try again.")
	}

	if bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(password)) != nil {
		return 0, "", errWrong
	}
	return userID, name, nil
}

// el error que devuelve ya es el mensaje para el usuario
func registerUser(username string, password string, conn *pgx.Conn) (int, error) {
	errTaken := errors.New("That username is already taken.")
	errGeneric := errors.New("Something went wrong, please try again.")

	// el UNIQUE de la base distingue mayusculas; aqui "Ash" y "ash" cuentan como el mismo
	var taken bool
	err := conn.QueryRow(
		context.Background(),
		"SELECT EXISTS (SELECT 1 FROM usuario WHERE lower(nombre_usuario) = lower($1))",
		username,
	).Scan(&taken)
	if err != nil {
		log.Println("error checking username:", err)
		return 0, errGeneric
	}
	if taken {
		return 0, errTaken
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Println("error generating the hash:", err)
		return 0, errGeneric
	}

	var userID int
	err = conn.QueryRow(
		context.Background(),
		"INSERT INTO usuario (nombre_usuario, pswd_usuario) VALUES ($1, $2) RETURNING id_usuario",
		username, string(hashed),
	).Scan(&userID)
	if err != nil {
		// dos registros con el mismo nombre al mismo tiempo
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return 0, errTaken
		}
		log.Println("error inserting user:", err)
		return 0, errGeneric
	}

	return userID, nil
}
