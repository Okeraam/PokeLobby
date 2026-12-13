// Datos que se le pasan a las plantillas.
package main

type PokeBox struct {
	PID          int
	Name         string
	TotalStats   int
	Shiny        bool
	SpriteURL    string
	BoxSpriteURL string
}

type ShopItem struct {
	ID        int // id_tienda
	Name      string
	Price     int
	Shiny     bool
	SpriteURL string
	Stock     *int // nil = ilimitado
	SoldOut   bool
}

type PageData struct {
	Title    string
	Path     string // pagina actual, para regresar aqui despues de un POST
	LoggedIn bool
	Username string
	Coins    int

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

	//pues pa la deili chop gg
	DailyShop []ShopItem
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
