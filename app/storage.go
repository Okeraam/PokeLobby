// Archivos en Supabase Storage (fotos de perfil). En Vercel no se puede
// escribir en disco, asi que las fotos se suben a un bucket publico.
package app

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const pfpBucket = "pfp"

var storageClient = &http.Client{Timeout: 20 * time.Second}

// SUPABASE_URL es opcional: si falta se arma con el usuario del pooler (postgres.<ref>)
func supabaseURL() string {
	if u := os.Getenv("SUPABASE_URL"); u != "" {
		return strings.TrimRight(u, "/")
	}
	if _, ref, ok := strings.Cut(os.Getenv("DB_USER"), "."); ok {
		return "https://" + ref + ".supabase.co"
	}
	return ""
}

func storageRequest(ctx context.Context, method, path, contentType string, body io.Reader) error {
	key := os.Getenv("SUPABASE_SERVICE_KEY")
	base := supabaseURL()
	if key == "" || base == "" {
		return fmt.Errorf("storage not configured: SUPABASE_SERVICE_KEY is missing")
	}

	req, err := http.NewRequestWithContext(ctx, method, base+"/storage/v1/object/"+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("apikey", key)
	req.Header.Set("Authorization", "Bearer "+key)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	resp, err := storageClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 500))
		return fmt.Errorf("storage %s %s: %s %s", method, path, resp.Status, msg)
	}
	return nil
}

// sube el archivo y devuelve su URL publica
func uploadPublic(ctx context.Context, bucket, name, contentType string, content []byte) (string, error) {
	path := bucket + "/" + url.PathEscape(name)
	if err := storageRequest(ctx, http.MethodPost, path, contentType, bytes.NewReader(content)); err != nil {
		return "", err
	}
	return publicURLPrefix(bucket) + url.PathEscape(name), nil
}

// borra un archivo a partir de su URL publica; si no es de este bucket no hace nada
func deletePublic(ctx context.Context, bucket, publicURL string) error {
	name, ok := strings.CutPrefix(publicURL, publicURLPrefix(bucket))
	if !ok || name == "" {
		return nil
	}
	return storageRequest(ctx, http.MethodDelete, bucket+"/"+name, "", nil)
}

func publicURLPrefix(bucket string) string {
	return supabaseURL() + "/storage/v1/object/public/" + bucket + "/"
}
