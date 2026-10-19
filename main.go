package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"
)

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
		http.Error(w, "template not found: "+page, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.ExecuteTemplate(w, "layout.html", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// sesiones en memoria: token de la cookie -> id_usuario.
// Se pierden si se reinicia el servidor (hay que volver a iniciar sesion).
var sessions = struct {
	sync.Mutex
	users map[string]int
}{users: map[string]int{}}

const sessionCookie = "session"

func startSession(w http.ResponseWriter, userID int) error {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return err
	}
	token := hex.EncodeToString(b)

	sessions.Lock()
	sessions.users[token] = userID
	sessions.Unlock()

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	return nil
}

func sessionUserID(r *http.Request) (int, bool) {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil {
		return 0, false
	}
	sessions.Lock()
	defer sessions.Unlock()
	userID, ok := sessions.users[cookie.Value]
	return userID, ok
}

func endSession(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(sessionCookie); err == nil {
		sessions.Lock()
		delete(sessions.users, cookie.Value)
		sessions.Unlock()
	}
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: "", Path: "/", MaxAge: -1})
}

// llena los datos de la barra de arriba con el usuario de la sesion
func loadSession(r *http.Request, conn *pgx.Conn, data *PageData) {
	data.Path = r.URL.RequestURI()

	userID, ok := sessionUserID(r)
	if !ok {
		return
	}

	// segundos que faltan para la siguiente recompensa (NULL = nunca ha reclamado).
	// id_usuario es bigint en la base y la funcion recibe integer, por eso el cast
	var secondsLeft *int
	err := conn.QueryRow(
		context.Background(),
		`SELECT nombre_usuario, monedas,
		        GREATEST(EXTRACT(EPOCH FROM fn_proxima_recompensa(id_usuario::int) - now()), 0)::int
		   FROM usuario WHERE id_usuario = $1`,
		userID,
	).Scan(&data.Username, &data.Coins, &secondsLeft)
	if err != nil {
		if err != pgx.ErrNoRows {
			log.Println("error loading session user:", err)
		}
		return
	}

	data.LoggedIn = true
	if secondsLeft == nil || *secondsLeft == 0 {
		data.CanClaim = true
	} else {
		data.NextClaim = fmt.Sprintf("%dh %02dm", *secondsLeft/3600, (*secondsLeft%3600)/60)
	}
}

// solo deja regresar a rutas de este mismo sitio
func safeNext(next string) string {
	if strings.HasPrefix(next, "/") && !strings.HasPrefix(next, "//") && !strings.HasPrefix(next, "/\\") {
		return next
	}
	return "/"
}

func indexHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	data := PageData{
		Title: "PokeLobby",
	}

	conn, err := dbconection()
	if err != nil {
		// la pagina de inicio se puede ver aunque no haya base de datos
		log.Println("error connecting to the db:", err)
	} else {
		defer conn.Close(context.Background())
		loadSession(r, conn, &data)
	}

	render(w, "index.html", data)
}

func profileHandler(w http.ResponseWriter, r *http.Request) {
	username := r.URL.Query().Get("user")

	data := PageData{}

	conn, err := dbconection()
	if err != nil {
		log.Println("error connecting to the db:", err)
		http.Error(w, "could not connect to the database", http.StatusInternalServerError)
		return
	}
	defer conn.Close(context.Background())
	loadSession(r, conn, &data)

	// sin ?user= se muestra la caja propia
	if username == "" && data.LoggedIn {
		username = data.Username
	}
	data.Title = "PokeLobby - " + username
	data.ProfileUsername = username

	if username == "" {
		render(w, "profile.html", data)
		return
	}

	var userID int
	var pfp *string
	err = conn.QueryRow(
		context.Background(),
		"SELECT id_usuario, nombre_usuario, pfp_usuario FROM usuario WHERE nombre_usuario = $1",
		username,
	).Scan(&userID, &data.ProfileUsername, &pfp)
	if err == pgx.ErrNoRows {
		render(w, "profile.html", data)
		return
	}
	if err != nil {
		log.Println("error loading user:", err)
		http.Error(w, "error loading the profile", http.StatusInternalServerError)
		return
	}
	data.ProfileFound = true
	if pfp != nil {
		data.ProfilePhotoURL = *pfp
	}
	if sessionID, ok := sessionUserID(r); ok && sessionID == userID {
		data.IsOwnProfile = true
		data.PhotoError = photoErrors[r.URL.Query().Get("photo_error")]
	}

	// cada usuario tiene una sola caja (la Caja 1)
	var capacity int
	err = conn.QueryRow(
		context.Background(),
		"SELECT capacidad FROM caja WHERE id_usuario = $1 ORDER BY numero LIMIT 1",
		userID,
	).Scan(&capacity)
	if err != nil && err != pgx.ErrNoRows {
		log.Println("error loading box:", err)
		http.Error(w, "error loading the box", http.StatusInternalServerError)
		return
	}

	rows, err := conn.Query(
		context.Background(),
		`SELECT e.id_existencia,
		        COALESCE(e.apodo, p.nombre_poke),
		        COALESCE(p.total_stats, 0),
		        e.es_shiny,
		        COALESCE(CASE WHEN e.es_shiny THEN p.spriteshiny_url ELSE p.sprite_url END, ''),
		        COALESCE(p.boxsprite_url, '')
		   FROM pokemon_existencia e
		   JOIN pokemon p ON p.id_pokemon = e.id_pokemon
		   JOIN caja c    ON c.id_caja = e.id_caja
		  WHERE e.id_usuario = $1
		  ORDER BY c.numero, e.fecha_obtencion, e.id_existencia`,
		userID,
	)
	if err != nil {
		log.Println("error loading box pokemon:", err)
		http.Error(w, "error loading the box", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var p PokeBox
		if err := rows.Scan(&p.PID, &p.Name, &p.TotalStats, &p.Shiny, &p.SpriteURL, &p.BoxSpriteURL); err != nil {
			log.Println("error reading box pokemon:", err)
			http.Error(w, "error loading the box", http.StatusInternalServerError)
			return
		}
		data.Box = append(data.Box, p)
	}
	if err := rows.Err(); err != nil {
		log.Println("error reading box pokemon:", err)
		http.Error(w, "error loading the box", http.StatusInternalServerError)
		return
	}

	// los espacios que sobran se pintan vacios
	if capacity > len(data.Box) {
		data.EmptySlots = capacity - len(data.Box)
	}

	render(w, "profile.html", data)
}

func marketHandler(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	data := PageData{
		Title: "PokeLobby - Market",

		FilterName:     q.Get("pokemon"),
		FilterMinPrice: q.Get("min_price"),
		FilterMaxPrice: q.Get("max_price"),
		FilterShiny:    q.Get("shiny"),
	}

	conn, err := dbconection()
	if err != nil {
		log.Println("error connecting to the db:", err)
		http.Error(w, "could not connect to the database", http.StatusInternalServerError)
		return
	}
	defer conn.Close(context.Background())

	loadSession(r, conn, &data)

	// los filtros vacios (o invalidos) llegan como NULL y no filtran nada
	rows, err := conn.Query(
		context.Background(),
		`SELECT id_publicacion, id_existencia, nombre_poke, precio, publicador, es_shiny, COALESCE(sprite, '')
		   FROM v_publicaciones_activas
		  WHERE tipo = 'venta'
		    AND ($1::text IS NULL OR nombre_poke ILIKE '%' || $1::text || '%')
		    AND ($2::int  IS NULL OR precio >= $2::int)
		    AND ($3::int  IS NULL OR precio <= $3::int)
		    AND ($4::bool IS NULL OR es_shiny = $4::bool)
		  ORDER BY fecha_publi DESC`,
		optText(data.FilterName), optInt(data.FilterMinPrice), optInt(data.FilterMaxPrice), optShiny(data.FilterShiny),
	)
	if err != nil {
		log.Println("error loading listings:", err)
		http.Error(w, "error loading the market", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var l MarketListing
		if err := rows.Scan(&l.ID, &l.PID, &l.Name, &l.Price, &l.Owner, &l.Shiny, &l.SpriteURL); err != nil {
			log.Println("error reading listing:", err)
			http.Error(w, "error loading the market", http.StatusInternalServerError)
			return
		}
		data.Listings = append(data.Listings, l)
	}
	if err := rows.Err(); err != nil {
		log.Println("error reading listings:", err)
		http.Error(w, "error loading the market", http.StatusInternalServerError)
		return
	}

	render(w, "market.html", data)
}

func tradeHandler(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	data := PageData{
		Title: "PokeLobby - Trade",

		TradeFilterName:   q.Get("pokemon"),
		TradeFilterWanted: q.Get("wanted"),
		TradeFilterShiny:  q.Get("shiny"),
	}

	conn, err := dbconection()
	if err != nil {
		log.Println("error connecting to the db:", err)
		http.Error(w, "could not connect to the database", http.StatusInternalServerError)
		return
	}
	defer conn.Close(context.Background())

	loadSession(r, conn, &data)

	rows, err := conn.Query(
		context.Background(),
		`SELECT id_publicacion, id_existencia, nombre_poke, nombre_poke_pedido, pedido_shiny,
		        publicador, es_shiny, COALESCE(sprite, '')
		   FROM v_publicaciones_activas
		  WHERE tipo = 'intercambio'
		    AND ($1::text IS NULL OR nombre_poke ILIKE '%' || $1::text || '%')
		    AND ($2::text IS NULL OR nombre_poke_pedido ILIKE '%' || $2::text || '%')
		    AND ($3::bool IS NULL OR es_shiny = $3::bool)
		  ORDER BY fecha_publi DESC`,
		optText(data.TradeFilterName), optText(data.TradeFilterWanted), optShiny(data.TradeFilterShiny),
	)
	if err != nil {
		log.Println("error loading trades:", err)
		http.Error(w, "error loading the trades", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var t TradeListing
		var wantedShiny *bool
		if err := rows.Scan(&t.ID, &t.PID, &t.Name, &t.Wanted, &wantedShiny, &t.Owner, &t.Shiny, &t.SpriteURL); err != nil {
			log.Println("error reading trade:", err)
			http.Error(w, "error loading the trades", http.StatusInternalServerError)
			return
		}
		if wantedShiny != nil {
			if *wantedShiny {
				t.Wanted += " (shiny)"
			} else {
				t.Wanted += " (no shiny)"
			}
		}
		data.Trades = append(data.Trades, t)
	}
	if err := rows.Err(); err != nil {
		log.Println("error reading trades:", err)
		http.Error(w, "error loading the trades", http.StatusInternalServerError)
		return
	}

	render(w, "trade.html", data)
}

func dailyHandler(w http.ResponseWriter, r *http.Request) {
	data := PageData{
		Title: "PokeLobby - DailyShop",
	}

	conn, err := dbconection()
	if err != nil {
		log.Println("error connecting to the db:", err)
		http.Error(w, "could not connect to the database", http.StatusInternalServerError)
		return
	}
	defer conn.Close(context.Background())

	loadSession(r, conn, &data)

	// articulos de la rotacion vigente (es la misma para todos)
	rows, err := conn.Query(
		context.Background(),
		`SELECT t.id_tienda, p.nombre_poke, t.precio, t.es_shiny,
		        COALESCE(CASE WHEN t.es_shiny THEN p.spriteshiny_url ELSE p.sprite_url END, ''),
		        t.stock
		   FROM tienda_diaria t
		   JOIN rotacion_tienda r ON r.id_rotacion = t.id_rotacion
		   JOIN pokemon p         ON p.id_pokemon = t.id_pokemon
		  WHERE now() >= r.fecha_inicio AND now() < r.fecha_fin
		  ORDER BY t.id_tienda`,
	)
	if err != nil {
		log.Println("error loading daily shop:", err)
		http.Error(w, "error loading the shop", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var item ShopItem
		if err := rows.Scan(&item.ID, &item.Name, &item.Price, &item.Shiny, &item.SpriteURL, &item.Stock); err != nil {
			log.Println("error reading shop item:", err)
			http.Error(w, "error loading the shop", http.StatusInternalServerError)
			return
		}
		item.SoldOut = item.Stock != nil && *item.Stock <= 0
		data.DailyShop = append(data.DailyShop, item)
	}
	if err := rows.Err(); err != nil {
		log.Println("error reading daily shop:", err)
		http.Error(w, "error loading the shop", http.StatusInternalServerError)
		return
	}

	render(w, "dailyshop.html", data)
}

// helpers para los filtros: un valor vacio o invalido se vuelve nil (NULL)
func optText(v string) *string {
	v = strings.TrimSpace(v)
	if v == "" {
		return nil
	}
	return &v
}

func optInt(v string) *int {
	n, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil {
		return nil
	}
	return &n
}

func optShiny(v string) *bool {
	var b bool
	switch v {
	case "yes":
		b = true
	case "no":
		b = false
	default:
		return nil
	}
	return &b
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
		log.Println("error connecting to the db:", err)
		http.Error(w, "could not connect to the database", http.StatusInternalServerError)
		return
	}
	defer man.Close(context.Background())

	userID, ok := verifyCred(username, password, man)
	if !ok {
		render(w, "index.html", PageData{Title: "PokeLobby"})
		fmt.Printf("Error")
		return
	}

	if err := startSession(w, userID); err != nil {
		log.Println("error starting session:", err)
		http.Error(w, "could not log in", http.StatusInternalServerError)
		return
	}
	fmt.Printf("Succesful")
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func registerHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	username := r.FormValue("username")
	password := r.FormValue("password")

	if username == "" || password == "" || password != r.FormValue("confirm_password") {
		render(w, "index.html", PageData{Title: "PokeLobby"})
		fmt.Printf("Error")
		return
	}

	man, err := dbconection()
	if err != nil {
		log.Println("error connecting to the db:", err)
		http.Error(w, "could not connect to the database", http.StatusInternalServerError)
		return
	}
	defer man.Close(context.Background())

	userID, ok := registerUser(username, password, man)
	if !ok {
		render(w, "index.html", PageData{Title: "PokeLobby"})
		fmt.Printf("Error")
		return
	}

	if err := startSession(w, userID); err != nil {
		log.Println("error starting session:", err)
		http.Error(w, "could not log in", http.StatusInternalServerError)
		return
	}
	fmt.Printf("Succesful")
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func logoutHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	endSession(w, r)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// reclama las 100 monedas; la base valida que hayan pasado 6 horas
func claimHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}

	userID, ok := sessionUserID(r)
	if !ok {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	conn, err := dbconection()
	if err != nil {
		log.Println("error connecting to the db:", err)
		http.Error(w, "could not connect to the database", http.StatusInternalServerError)
		return
	}
	defer conn.Close(context.Background())

	var balance int
	err = conn.QueryRow(context.Background(), "SELECT reclamar_monedas($1)", userID).Scan(&balance)
	if err != nil {
		log.Println("error claiming coins:", err)
	}

	http.Redirect(w, r, safeNext(r.FormValue("next")), http.StatusSeeOther)
}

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
		if strings.HasSuffix(r.URL.Path, "/") {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		h.ServeHTTP(w, r)
	})
}

func verifyCred(username string, password string, conn *pgx.Conn) (int, bool) {
	var userID int
	var storedHash string
	err := conn.QueryRow(
		context.Background(),
		"SELECT id_usuario, pswd_usuario FROM usuario WHERE nombre_usuario = $1",
		username,
	).Scan(&userID, &storedHash)

	if err != nil {
		if err != pgx.ErrNoRows {
			log.Println("error:", err)
		}
		return 0, false
	}
	err = bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(password))
	return userID, err == nil
}

func registerUser(username string, password string, conn *pgx.Conn) (int, bool) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Println("error generating the hash:", err)
		return 0, false
	}

	var userID int
	err = conn.QueryRow(
		context.Background(),
		"INSERT INTO usuario (nombre_usuario, pswd_usuario) VALUES ($1, $2) RETURNING id_usuario",
		username, string(hashed),
	).Scan(&userID)
	if err != nil {
		log.Println("error insertando usuario:", err)
		return 0, false
	}

	return userID, true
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

	uploadsFS := http.FileServer(http.Dir("uploads"))
	mux.Handle("/uploads/", http.StripPrefix("/uploads/", noDirListing(uploadsFS)))

	mux.HandleFunc("/", indexHandler)
	mux.HandleFunc("/profile", profileHandler)
	mux.HandleFunc("/profile/photo", profilePhotoHandler)
	mux.HandleFunc("/market", marketHandler)
	mux.HandleFunc("/trade", tradeHandler)
	mux.HandleFunc("/dailyshop", dailyHandler)
	mux.HandleFunc("/login", loginHandler)
	mux.HandleFunc("/register", registerHandler)
	mux.HandleFunc("/logout", logoutHandler)
	mux.HandleFunc("/claim", claimHandler)

	log.Println("PokeLobby corriendo en http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))

}
