// Cambio de foto de perfil y archivos subidos.
package app

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
)

// fotos de perfil: se suben a Supabase Storage (bucket pfp) y en la base va su URL publica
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

	photoURL, err := uploadPublic(r.Context(), pfpBucket, fileName, http.DetectContentType(content), content)
	if err != nil {
		log.Println("error uploading photo:", err)
		fail("save")
		return
	}

	var oldPhoto *string
	err = db.QueryRow(
		context.Background(),
		`UPDATE usuario u SET pfp_usuario = $1
		   FROM usuario old
		  WHERE u.id_usuario = $2 AND old.id_usuario = u.id_usuario
		  RETURNING old.pfp_usuario`,
		photoURL, userID,
	).Scan(&oldPhoto)
	if err != nil {
		log.Println("error updating photo:", err)
		if err := deletePublic(context.Background(), pfpBucket, photoURL); err != nil {
			log.Println("error deleting unused photo:", err)
		}
		fail("save")
		return
	}

	// borrar la foto anterior si era una de las que subimos nosotros
	if oldPhoto != nil {
		if err := deletePublic(context.Background(), pfpBucket, *oldPhoto); err != nil {
			log.Println("error deleting old photo:", err)
		}
	}

	http.Redirect(w, r, "/profile", http.StatusSeeOther)
}
