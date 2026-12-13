// Sesiones en memoria y datos de la barra de arriba.
package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"

	"github.com/jackc/pgx/v5"
)

// sesiones en memoria: token de la cookie -> id_usuario.
// Se pierden si se reinicia el servidor (hay que volver a iniciar sesion).
var sessions = struct {
	sync.Mutex
	users map[string]int
}{users: map[string]int{}}

const sessionCookie = "session"

func startSession(w http.ResponseWriter, userID int) error {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return err
	}
	token := hex.EncodeToString(b)

	sessions.Lock()
	sessions.users[token] = userID
	sessions.Unlock()

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	return nil
}

func sessionUserID(r *http.Request) (int, bool) {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil {
		return 0, false
	}
	sessions.Lock()
	defer sessions.Unlock()
	userID, ok := sessions.users[cookie.Value]
	return userID, ok
}

func endSession(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(sessionCookie); err == nil {
		sessions.Lock()
		delete(sessions.users, cookie.Value)
		sessions.Unlock()
	}
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: "", Path: "/", MaxAge: -1})
}

// llena los datos de la barra de arriba con el usuario de la sesion
func loadSession(r *http.Request, conn *pgx.Conn, data *PageData) {
	data.Path = r.URL.RequestURI()

	userID, ok := sessionUserID(r)
	if !ok {
		return
	}

	// segundos que faltan para la siguiente recompensa (NULL = nunca ha reclamado).
	// id_usuario es bigint en la base y la funcion recibe integer, por eso el cast
	var secondsLeft *int
	err := conn.QueryRow(
		context.Background(),
		`SELECT nombre_usuario, monedas,
		        GREATEST(EXTRACT(EPOCH FROM fn_proxima_recompensa(id_usuario::int) - now()), 0)::int
		   FROM usuario WHERE id_usuario = $1`,
		userID,
	).Scan(&data.Username, &data.Coins, &secondsLeft)
	if err != nil {
		if err != pgx.ErrNoRows {
			log.Println("error loading session user:", err)
		}
		return
	}

	data.LoggedIn = true
	if secondsLeft == nil || *secondsLeft == 0 {
		data.CanClaim = true
	} else {
		data.NextClaim = fmt.Sprintf("%dh %02dm", *secondsLeft/3600, (*secondsLeft%3600)/60)
	}
}

// solo deja regresar a rutas de este mismo sitio
func safeNext(next string) string {
	if strings.HasPrefix(next, "/") && !strings.HasPrefix(next, "//") && !strings.HasPrefix(next, "/\\") {
		return next
	}
	return "/"
}
