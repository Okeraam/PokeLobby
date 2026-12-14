// Mensajes de un solo uso ("flash") que se muestran despues de una accion.
package main

import (
	"encoding/base64"
	"net/http"
	"strings"
)

const flashCookie = "flash"

// guarda el mensaje para mostrarlo en la siguiente pagina.
// kind es "success" o "error"
func setFlash(w http.ResponseWriter, kind, msg string) {
	value := base64.RawURLEncoding.EncodeToString([]byte(kind + "|" + msg))
	http.SetCookie(w, &http.Cookie{
		Name:     flashCookie,
		Value:    value,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}

// lee el mensaje pendiente (si hay) y lo borra para que no se repita
func popFlash(w http.ResponseWriter, r *http.Request, data *PageData) {
	cookie, err := r.Cookie(flashCookie)
	if err != nil {
		return
	}
	http.SetCookie(w, &http.Cookie{Name: flashCookie, Value: "", Path: "/", MaxAge: -1})

	raw, err := base64.RawURLEncoding.DecodeString(cookie.Value)
	if err != nil {
		return
	}
	kind, msg, ok := strings.Cut(string(raw), "|")
	if !ok || (kind != "success" && kind != "error") {
		return
	}
	data.FlashKind = kind
	data.FlashMsg = msg
}

// manda de regreso a la pagina indicada con un mensaje
func redirectWithFlash(w http.ResponseWriter, r *http.Request, next, kind, msg string) {
	setFlash(w, kind, msg)
	http.Redirect(w, r, safeNext(next), http.StatusSeeOther)
}
