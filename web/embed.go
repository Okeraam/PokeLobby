// Archivos de la pagina (plantillas, CSS/JS e imagenes) metidos dentro del
// ejecutable. Asi el servidor no depende de la carpeta desde donde se corre,
// ni en local ni en Vercel.
//
// Va en su propia carpeta (y no en la raiz) porque Vercel pone su propio
// package main en la raiz del modulo al compilar.
package web

import "embed"

//go:embed templates static resources
var Files embed.FS
