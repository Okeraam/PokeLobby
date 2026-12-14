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
// y el mensaje pendiente de la accion anterior
func loadSession(w http.ResponseWriter, r *http.Request, conn *pgx.Conn, data *PageData) {
	data.Path = r.URL.RequestURI()
	popFlash(w, r, data)

	// despues de un login/registro fallido se vuelve a abrir el modal con el error adentro
	if mode := r.URL.Query().Get("auth"); mode == "login" || mode == "register" {
		data.AuthMode = mode
		data.AuthUsername = r.URL.Query().Get("auth_user")
		if data.FlashKind == "error" {
			data.AuthError, data.FlashKind, data.FlashMsg = data.FlashMsg, "", ""
		}
	}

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
		        GREATEST(EXTRACT(EPOCH FROM fn_proxima_recompensa(id_usuario::int) - now()), 0)::int,
		        -- ofertas pendientes a mis trades, para el aviso del menu
		        (SELECT count(*) FROM propuesta_intercambio pr
		           JOIN publicacion pu ON pu.id_publicacion = pr.id_publicacion
		          WHERE pu.id_usuario_publicador = usuario.id_usuario AND pr.estado = 'pendiente')
		   FROM usuario WHERE id_usuario = $1`,
		userID,
	).Scan(&data.Username, &data.Coins, &secondsLeft, &data.PendingOffers)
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

// para acciones que necesitan sesion: si no hay, regresa a next con un aviso
func requireUser(w http.ResponseWriter, r *http.Request, next string) (int, bool) {
	userID, ok := sessionUserID(r)
	if !ok {
		redirectWithFlash(w, r, next, "error", "You need to log in first.")
	}
	return userID, ok
}
