// Datos que se le pasan a las plantillas.
package app

type PokeBox struct {
	PID          int
	Name         string
	TotalStats   int
	Shiny        bool
	SpriteURL    string
	BoxSpriteURL string

	// publicacion activa de este Pokemon (ListingID = 0 si no esta publicado)
	ListingID     int
	ListingType   string // "venta" o "intercambio"
	ListingPrice  int
	ListingWanted string
}

type ShopItem struct {
	ID        int // id_tienda
	Name      string
	Price     int
	Shiny     bool
	SpriteURL string
	Stock     *int // nil = ilimitado
	SoldOut   bool
	Bought    bool // el usuario ya llego al limite de compra de este articulo
}

type PageData struct {
	Title    string
	Path     string // pagina actual, para regresar aqui despues de un POST
	LoggedIn bool
	Username string
	Coins    int
	IsAdmin  bool // ve el panel /admin y puede quitar publicaciones ajenas

	// mensaje de exito o error de la accion anterior
	FlashKind string // "success" o "error"
	FlashMsg  string

	// modal de login/register que se abre solo despues de un error
	AuthMode     string // "login", "register" o "" (cerrado)
	AuthError    string
	AuthUsername string

	PendingOffers int // ofertas recibidas sin responder

	// recompensa de 100 monedas cada 6 horas
	CanClaim  bool
	NextClaim string

	// estos son para profile
	ProfileUsername string
	ProfilePhotoURL string
	ProfileFound    bool
	IsOwnProfile    bool   // el perfil es del usuario con sesion: puede cambiar su foto
	PhotoError      string // mensaje si fallo el cambio de foto
	Box             []PokeBox
	EmptySlots      int
	PokemonNames    []string // para autocompletar el Pokemon pedido al publicar un trade

	// estons para market
	Listings       []MarketListing
	FilterName     string
	FilterMinPrice string
	FilterMaxPrice string
	FilterShiny    string

	Trades            []TradeListing
	TradeFilterName   string
	TradeFilterWanted string
	TradeFilterShiny  string

	// pagina para ofrecer un Pokemon a un trade
	OfferTrade      TradeListing
	OfferCandidates []PokeBox

	// pagina de ofertas
	ReceivedOffers []Offer
	SentOffers     []Offer

	//pues pa la deili chop gg
	DailyShop    []ShopItem
	NextRotation string

	// ranking de cajas
	Ranking []RankingEntry

	// panel de admin
	AdminUsers    []AdminUser
	AdminListings []AdminListing
}

// un jugador en el ranking, con el valor total de su caja
type RankingEntry struct {
	Rank     int // los empates comparten puesto
	Name     string
	PhotoURL string
	Value    int // suma del valor de todos sus Pokemon
	Pokemon  int // cuantos tiene

	// su Pokemon mas valioso
	BestName   string
	BestShiny  bool
	BestSprite string
	BestValue  int
}

type AdminUser struct {
	Name    string
	Coins   int
	Pokemon int // cuantos tiene en su caja
	IsAdmin bool
}

// publicacion activa (venta o trade) en la lista del panel de admin
type AdminListing struct {
	ID     int // id_publicacion
	Type   string
	Name   string
	Shiny  bool
	Price  int
	Wanted string
	Owner  string
}

type MarketListing struct {
	ID        int // id_publicacion
	PID       int
	Name      string
	Price     int
	Owner     string
	Shiny     bool
	SpriteURL string
}

type TradeListing struct {
	ID        int // id_publicacion
	PID       int
	Name      string
	Wanted    string
	Owner     string
	Shiny     bool
	SpriteURL string
}

// propuesta de intercambio: un Pokemon ofrecido a cambio del de una publicacion
type Offer struct {
	ID     int // id_propuesta
	Status string

	// el Pokemon de la publicacion (lo que se pide a cambio)
	TradeName   string
	TradeShiny  bool
	TradeSprite string

	// el Pokemon ofrecido
	OfferedName   string
	OfferedShiny  bool
	OfferedSprite string
	OfferedStats  int

	User string // quien ofrece (recibidas) o el dueño del trade (enviadas)
}
