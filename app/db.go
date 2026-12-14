// Conexion a la base de datos: un pool que se abre una vez al arrancar el servidor.
package app

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// pool compartido por todos los handlers. Cada consulta toma una conexion
// libre y la regresa al terminar, asi no se abre una conexion nueva por peticion.
var db *pgxpool.Pool

func openDB() error {
	connStr := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"),
	)

	config, err := pgxpool.ParseConfig(connStr)
	if err != nil {
		return err
	}
	// el pooler de Supabase tiene pocas conexiones en el plan gratis
	config.MaxConns = 10
	config.MaxConnIdleTime = 5 * time.Minute
	if os.Getenv("VERCEL") != "" {
		// en Vercel hay varias copias del servidor a la vez: pocas conexiones por copia
		config.MaxConns = 3
		config.MaxConnIdleTime = time.Minute
	}
	// el Transaction Pooler (puerto 6543) no soporta prepared statements con nombre;
	// este modo no los usa y funciona con los dos poolers
	config.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeExec

	db, err = pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		return err
	}

	// el pool conecta hasta que se usa: probarlo ahora para avisar si algo esta mal
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return db.Ping(ctx)
}
