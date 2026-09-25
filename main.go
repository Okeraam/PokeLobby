package main

import (
	"context"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"
)

type PokeBox struct {
	PID       int
	Name      string
	BasePrice int
	Shiny     bool
	SpriteURL string
}

type PageData struct {
	Title    string
	LoggedIn bool
	Username string
	Coins    int

	// estos son para profile
	ProfileUsername string
	ProfilePhotoURL string
	Box             []PokeBox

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
	DailyShop []PokeBox
}

type MarketListing struct {
	PID       int
	Name      string
	Price     int
	Owner     string
	Shiny     bool
	SpriteURL string
}

type TradeListing struct {
	PID       int
	Name      string
	Wanted    string
	Owner     string
	Shiny     bool
	SpriteURL string
}

var templates = map[string]*template.Template{}

var pageFiles = []string{
	"index.html",
	"profile.html",
	"market.html",
	"trade.html",
	"dailyshop.html",
}

func init() {
	for _, page := range pageFiles {
		tmpl := template.Must(template.ParseFiles("templates/layout.html", "templates/"+page))
		templates[page] = tmpl
	}
}

func render(w http.ResponseWriter, page string, data PageData) {
	tmpl, ok := templates[page]
	if !ok {
		http.Error(w, "plantilla no encontrada: "+page, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.ExecuteTemplate(w, "layout.html", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func indexHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	data := PageData{
		Title:    "PokeLobby",
		LoggedIn: false,
	}

	render(w, "index.html", data)
}

func profileHandler(w http.ResponseWriter, r *http.Request) {
	//if r.URL.Path != "/profile" {
	//	http.NotFound(w, r)
	//	return
	//}

	username := r.URL.Query().Get("user")
	if username == "" {
		username = "Username"
	}

	box := make([]PokeBox, 0, 30)
	for i := 0; i < 30; i++ {
		box = append(box, PokeBox{
			PID:       52 + i,
			Name:      "Bulbasaur",
			BasePrice: 100,
			Shiny:     i%7 == 0,                                                                         // solo de ejemplo
			SpriteURL: "https://raw.githubusercontent.com/PokeAPI/sprites/master/sprites/pokemon/1.png", // vendra de la api de los sprites luego
		})
	}

	data := PageData{
		Title:           "PokeLobby - " + username,
		LoggedIn:        false,
		ProfileUsername: "user123",
		ProfilePhotoURL: "",
		Box:             box,
	}

	render(w, "profile.html", data)
}

func marketHandler(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	listings := []MarketListing{
		{PID: 52, Name: "Bulbasaur", Price: 100, Owner: "user123", Shiny: false, SpriteURL: "https://raw.githubusercontent.com/PokeAPI/sprites/master/sprites/pokemon/1.png"},
		{PID: 52, Name: "Bulbasaur", Price: 100, Owner: "user123", Shiny: false, SpriteURL: "https://raw.githubusercontent.com/PokeAPI/sprites/master/sprites/pokemon/1.png"},
	}

	data := PageData{
		Title:    "PokeLobby - Market",
		LoggedIn: false,
		Username: "Username",
		Coins:    500,

		Listings:       listings,
		FilterName:     q.Get("pokemon"),
		FilterMinPrice: q.Get("min_price"),
		FilterMaxPrice: q.Get("max_price"),
		FilterShiny:    q.Get("shiny"),
	}

	render(w, "market.html", data)
}

func tradeHandler(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	trades := []TradeListing{
		{PID: 52, Name: "Bulbasaur", Wanted: "Charmander", Owner: "user123", Shiny: false, SpriteURL: "https://raw.githubusercontent.com/PokeAPI/sprites/master/sprites/pokemon/1.png"},
		{PID: 52, Name: "Bulbasaur", Wanted: "Charmander", Owner: "user123", Shiny: false, SpriteURL: "https://raw.githubusercontent.com/PokeAPI/sprites/master/sprites/pokemon/1.png"},
	}

	data := PageData{
		Title:    "PokeLobby - Market",
		LoggedIn: false,
		Username: "Username",
		Coins:    500,

		Trades:            trades,
		TradeFilterName:   q.Get("pokemon"),
		TradeFilterWanted: q.Get("wanted"),
		TradeFilterShiny:  q.Get("shiny"),
	}
	render(w, "trade.html", data)
}

func dailyHandler(w http.ResponseWriter, r *http.Request) {
	rotation := make([]PokeBox, 0, 5)
	for i := 0; i < 6; i++ {
		rotation = append(rotation, PokeBox{
			PID: i, Name: "Bulbasaur", BasePrice: 250 + i, Shiny: false, SpriteURL: "https://raw.githubusercontent.com/PokeAPI/sprites/master/sprites/pokemon/1.png",
		})
	}

	data := PageData{
		Title:    "PokeLobby - DailyShop",
		LoggedIn: false,
		Username: "Username",
		Coins:    500,

		DailyShop: rotation,
	}
	render(w, "dailyshop.html", data)
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}

	username := r.FormValue("username")
	password := r.FormValue("password")

	man, err := dbconection()
	if err != nil {
		log.Fatal("can't connect to the db")
	}

	if verifyCred(username, password, man) {
		data := PageData{
			Title:    "PokeLobby - Login",
			LoggedIn: true,
			Username: "username",
			Coins:    500,
		}
		render(w, "index.html", data)
		fmt.Printf("Succesful")
	} else {
		data := PageData{
			Title:    "PokeLobby",
			LoggedIn: false,
		}
		render(w, "index.html", data)
		fmt.Printf("Error")

	}
	man.Close(context.Background())
}

func registerHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	username := r.FormValue("username")
	password := r.FormValue("password")

	man, err := dbconection()
	if err != nil {
		log.Fatal("can't connect to the db")
	}
	if registerUser(username, password, man) {
		data := PageData{
			Title:    "PokeLobby",
			LoggedIn: true,
			Username: "username",
			Coins:    0,
		}
		render(w, "index.html", data)
		fmt.Printf("Succesful")
	} else {
		data := PageData{
			Title:    "PokeLobby",
			LoggedIn: false,
		}
		render(w, "index.html", data)
		fmt.Printf("Error")
	}
	man.Close(context.Background())
}

func verifyCred(username string, password string, conn *pgx.Conn) bool {
	var storedHash string
	err := conn.QueryRow(
		context.Background(),
		"SELECT pswd_usuario FROM usuario WHERE nombre_usuario = $1",
		username,
	).Scan(&storedHash)

	if err != nil {
		if err != pgx.ErrNoRows {
			log.Println("error:", err)
		}
		return false
	}
	err = bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(password))
	return err == nil
}

func registerUser(username string, password string, conn *pgx.Conn) bool {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Println("error generating the hash:", err)
		return false
	}

	_, err = conn.Exec(
		context.Background(),
		"INSERT INTO usuario (nombre_usuario, pswd_usuario) VALUES ($1, $2)",
		username, string(hashed),
	)
	if err != nil {
		log.Println("error insertando usuario:", err)
		return false
	}

	return true

}

func dbconection() (*pgx.Conn, error) {
	connStr := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"),
	)

	conn, err := pgx.Connect(context.Background(), connStr)
	if err != nil {
		return nil, err
	}
	return conn, nil
}

func main() {
	err := godotenv.Load()

	if err != nil {
		log.Fatal(".env file didn't load")
	}

	mux := http.NewServeMux()

	staticFS := http.FileServer(http.Dir("static"))
	mux.Handle("/static/", http.StripPrefix("/static/", staticFS))

	resourcesFS := http.FileServer(http.Dir("resources"))
	mux.Handle("/resources/", http.StripPrefix("/resources/", resourcesFS))

	mux.HandleFunc("/", indexHandler)
	mux.HandleFunc("/profile", profileHandler)
	mux.HandleFunc("/market", marketHandler)
	mux.HandleFunc("/trade", tradeHandler)
	mux.HandleFunc("/dailyshop", dailyHandler)
	mux.HandleFunc("/login", loginHandler)
	mux.HandleFunc("/register", registerHandler)

	log.Println("PokeLobby corriendo en http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))

}
