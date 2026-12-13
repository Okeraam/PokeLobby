// Cambio de foto de perfil y archivos subidos.
package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// fotos de perfil: se guardan en uploads/pfp y en la base va la ruta publica
const pfpDir = "uploads/pfp"
const maxPhotoSize = 5 << 20 // 5 MB

// solo formatos de foto comunes. El tipo se detecta por el contenido del
// archivo, no por la extension, para que no se pueda subir otra cosa renombrada
var photoTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/gif":  ".gif",
	"image/webp": ".webp",
}

var photoErrors = map[string]string{
	"format": "Only JPG, PNG, GIF or WEBP images are allowed.",
	"size":   "The image can't be larger than 5 MB.",
	"empty":  "No image was selected.",
	"save":   "Could not save the image, please try again.",
}

func profilePhotoHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}

	userID, ok := sessionUserID(r)
	if !ok {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	fail := func(code string) {
		http.Redirect(w, r, "/profile?photo_error="+code, http.StatusSeeOther)
	}

	// el limite cuenta todo el formulario, se deja un margen para los encabezados
	r.Body = http.MaxBytesReader(w, r.Body, maxPhotoSize+1024)
	file, _, err := r.FormFile("photo")
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			fail("size")
		} else {
			fail("empty")
		}
		return
	}
	defer file.Close()

	content, err := io.ReadAll(io.LimitReader(file, maxPhotoSize+1))
	if err != nil {
		fail("save")
		return
	}
	if len(content) == 0 {
		fail("empty")
		return
	}
	if len(content) > maxPhotoSize {
		fail("size")
		return
	}

	ext, ok := photoTypes[http.DetectContentType(content)]
	if !ok {
		fail("format")
		return
	}

	// nombre aleatorio para que el navegador no muestre la foto vieja de cache
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		fail("save")
		return
	}
	fileName := fmt.Sprintf("%d_%s%s", userID, hex.EncodeToString(b), ext)

	if err := os.MkdirAll(pfpDir, 0755); err != nil {
		log.Println("error creating photo dir:", err)
		fail("save")
		return
	}
	if err := os.WriteFile(filepath.Join(pfpDir, fileName), content, 0644); err != nil {
		log.Println("error saving photo:", err)
		fail("save")
		return
	}

	conn, err := dbconection()
	if err != nil {
		log.Println("error connecting to the db:", err)
		os.Remove(filepath.Join(pfpDir, fileName))
		http.Error(w, "could not connect to the database", http.StatusInternalServerError)
		return
	}
	defer conn.Close(context.Background())

	var oldPhoto *string
	err = conn.QueryRow(
		context.Background(),
		`UPDATE usuario u SET pfp_usuario = $1
		   FROM usuario old
		  WHERE u.id_usuario = $2 AND old.id_usuario = u.id_usuario
		  RETURNING old.pfp_usuario`,
		"/"+pfpDir+"/"+fileName, userID,
	).Scan(&oldPhoto)
	if err != nil {
		log.Println("error updating photo:", err)
		os.Remove(filepath.Join(pfpDir, fileName))
		fail("save")
		return
	}

	// borrar la foto anterior si era una de las que subimos nosotros
	if oldPhoto != nil && strings.HasPrefix(*oldPhoto, "/"+pfpDir+"/") {
		os.Remove(filepath.Join(pfpDir, filepath.Base(*oldPhoto)))
	}

	http.Redirect(w, r, "/profile", http.StatusSeeOther)
}

// sirve archivos sin mostrar el listado de la carpeta
func noDirListing(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// despues de StripPrefix, la raiz ("/uploads/") llega como ""
		if r.URL.Path == "" || strings.HasSuffix(r.URL.Path, "/") {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		h.ServeHTTP(w, r)
	})
}
