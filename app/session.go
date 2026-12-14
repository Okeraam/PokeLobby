// Sesiones (guardadas en la tabla sesion) y datos de la barra de arriba.
package app

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
)

const (
	sessionCookie = "session"
	sessionTTL    = 30 * 24 * time.Hour
	// en Vercel puede haber varias copias del servidor a la vez y cada una tiene
	// su cache: se vuelve a revisar la base seguido para que un logout hecho en
	// otra copia se note pronto
	sessionRecheck = time.Minute
)

// la tabla sesion es la que manda (sobrevive a reinicios del servidor);
// este cache evita ir a la base en cada peticion. Llave: hash del token.
type cachedSession struct {
	userID    int
	expires   time.Time
	checkedAt time.Time
}

var sessions = struct {
	sync.Mutex
	byHash map[string]cachedSession
}{byHash: map[string]cachedSession{}}

// en la base se guarda el SHA-256 del token, nunca el token de la cookie
func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func startSession(w http.ResponseWriter, r *http.Request, userID int) error {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return err
	}
	token := hex.EncodeToString(b)
	hash := hashToken(token)
	expires := time.Now().Add(sessionTTL)

	_, err := db.Exec(
		context.Background(),
		"INSERT INTO sesion (token_hash, id_usuario, expira) VALUES ($1, $2, $3)",
		hash, userID, expires,
	)
	if err != nil {
		return err
	}
	// de paso se limpian las sesiones vencidas de todos
	if _, err := db.Exec(context.Background(), "DELETE FROM sesion WHERE expira < now()"); err != nil {
		log.Println("error deleting expired sessions:", err)
	}

	sessions.Lock()
	sessions.byHash[hash] = cachedSession{userID: userID, expires: expires, checkedAt: time.Now()}
	sessions.Unlock()

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		Expires:  expires,
		MaxAge:   int(sessionTTL.Seconds()),
		Secure:   isHTTPS(r),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	return nil
}

func sessionUserID(r *http.Request) (int, bool) {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil || cookie.Value == "" {
		return 0, false
	}
	hash := hashToken(cookie.Value)

	sessions.Lock()
	cached, ok := sessions.byHash[hash]
	if ok && (time.Now().After(cached.expires) || time.Since(cached.checkedAt) > sessionRecheck) {
		delete(sessions.byHash, hash)
		ok = false
	}
	sessions.Unlock()
	if ok {
		return cached.userID, true
	}

	// no esta en el cache (o ya toca revisarla): se busca en la base
	err = db.QueryRow(
		context.Background(),
		"SELECT id_usuario, expira FROM sesion WHERE token_hash = $1 AND expira > now()",
		hash,
	).Scan(&cached.userID, &cached.expires)
	if err != nil {
		if err != pgx.ErrNoRows {
			log.Println("error loading session:", err)
		}
		return 0, false
	}

	cached.checkedAt = time.Now()
	sessions.Lock()
	sessions.byHash[hash] = cached
	sessions.Unlock()
	return cached.userID, true
}

func endSession(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(sessionCookie); err == nil && cookie.Value != "" {
		hash := hashToken(cookie.Value)
		sessions.Lock()
		delete(sessions.byHash, hash)
		sessions.Unlock()

		if _, err := db.Exec(context.Background(), "DELETE FROM sesion WHERE token_hash = $1", hash); err != nil {
			log.Println("error deleting session:", err)
		}
	}
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: "", Path: "/", MaxAge: -1})
}

// llena los datos de la barra de arriba con el usuario de la sesion
// y el mensaje pendiente de la accion anterior
func loadSession(w http.ResponseWriter, r *http.Request, data *PageData) {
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
	err := db.QueryRow(
		context.Background(),
		`SELECT nombre_usuario, monedas, es_admin,
		        GREATEST(EXTRACT(EPOCH FROM fn_proxima_recompensa(id_usuario::int) - now()), 0)::int,
		        -- ofertas pendientes a mis trades, para el aviso del menu
		        (SELECT count(*) FROM propuesta_intercambio pr
		           JOIN publicacion pu ON pu.id_publicacion = pr.id_publicacion
		          WHERE pu.id_usuario_publicador = usuario.id_usuario AND pr.estado = 'pendiente')
		   FROM usuario WHERE id_usuario = $1`,
		userID,
	).Scan(&data.Username, &data.Coins, &data.IsAdmin, &secondsLeft, &data.PendingOffers)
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
