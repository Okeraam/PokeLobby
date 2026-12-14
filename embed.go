// Archivos de la pagina (plantillas, CSS/JS e imagenes) metidos dentro del
// ejecutable. Asi el servidor no depende de la carpeta desde donde se corre,
// ni en local ni en Vercel.
package pokelobby

import "embed"

//go:embed templates static resources
var Files embed.FS
