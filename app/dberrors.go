// Traduce los errores de la base (en espanol) a mensajes en ingles para el usuario.
package app

import (
	"errors"
	"log"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
)

// mensajes que lanzan las funciones y triggers de la base (RAISE EXCEPTION)
var dbMessages = map[string]string{
	"Monedas insuficientes":                                  "You don't have enough coins.",
	"Tu caja está llena":                                     "Your box is full (30 Pokémon max). Sell or trade one first.",
	"La publicación no existe":                               "That listing doesn't exist.",
	"Esta publicación es de intercambio, no de venta":        "That listing is a trade, not a sale.",
	"Esta publicación ya no está disponible":                 "This listing is no longer available.",
	"No puedes comprar tu propia publicación":                "You can't buy your own listing.",
	"Ese artículo no existe en la tienda":                    "That item isn't in the shop.",
	"Este artículo ya no está en la tienda":                  "That item is no longer in the shop.",
	"Artículo agotado":                                       "That item is sold out.",
	"Ya alcanzaste el límite de compra de este artículo":     "You already bought this item today.",
	"La propuesta no existe":                                 "That offer doesn't exist.",
	"Esta propuesta ya fue respondida":                       "That offer was already answered.",
	"Solo quien publicó el intercambio puede aceptarlo":      "Only the owner of the trade can accept offers.",
	"Este intercambio ya no está activo":                     "This trade is no longer active.",
	"El Pokémon ofrecido ya no pertenece a quien lo ofreció": "The offered Pokémon no longer belongs to that user.",
	"Solo el dueño puede publicar este Pokémon":              "You can only list your own Pokémon.",
	"Esta publicación no acepta propuestas":                  "This listing doesn't accept offers.",
	"No puedes hacer una propuesta a tu propia publicación":  "You can't make an offer on your own trade.",
	"Ese Pokémon no es tuyo":                                 "That Pokémon isn't yours.",
	"Ese no es el Pokémon que se pide":                       "That's not the Pokémon this trade wants.",
	"El intercambio pide un Pokémon shiny":                   "This trade wants a shiny Pokémon.",
	"El intercambio pide un Pokémon no shiny":                "This trade wants a non-shiny Pokémon.",
	"Solo un administrador puede hacer esto":                 "Only an admin can do that.",
	"La cantidad no puede ser 0":                             "The amount can't be 0.",
	"Ese jugador no tiene tantas monedas":                    "That player doesn't have that many coins.",
	"Ese jugador no existe":                                  "That player doesn't exist.",
	"Ese Pokémon no existe":                                  "That Pokémon doesn't exist.",
	"La caja de ese jugador está llena":                      "That player's box is full (30 Pokémon max).",
	"Ese Pokémon fue liberado":                               "That Pokémon was released.",
	"Ese Pokémon ya fue liberado":                            "That Pokémon was already released.",
}

// restricciones unicas / CHECK que pueden saltar al publicar u ofrecer
var constraintMessages = map[string]string{
	"uq_publicacion_activa":  "That Pokémon is already listed.",
	"uq_propuesta_pendiente": "You already offered that Pokémon to this trade.",
	"chk_publicacion_tipo":   "The price must be greater than 0.",
}

var (
	reBoxFull = regexp.MustCompile(`^La caja \d+ está llena$`)
	reClaim   = regexp.MustCompile(`^Podrás reclamar de nuevo en (\d+) h (\d+) min$`)
)

// userMessage devuelve un mensaje para mostrar en la pagina. Los errores que
// no son de reglas del juego se registran en el log y se muestra uno generico.
func userMessage(err error) string {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		if msg, ok := dbMessages[pgErr.Message]; ok {
			return msg
		}
		if msg, ok := constraintMessages[pgErr.ConstraintName]; ok {
			return msg
		}
		if reBoxFull.MatchString(pgErr.Message) {
			return dbMessages["Tu caja está llena"]
		}
		if m := reClaim.FindStringSubmatch(pgErr.Message); m != nil {
			return "You can claim again in " + m[1] + "h " + m[2] + "m."
		}
		// numeros fuera de rango (ej. un precio enorme)
		if strings.HasPrefix(pgErr.Code, "22") {
			return "That value is not valid."
		}
	}
	log.Println("unexpected db error:", err)
	return "Something went wrong, please try again."
}
