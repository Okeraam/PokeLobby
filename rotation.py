"""
Rotacion de la Daily Shop.

Se deja corriendo (python rotation.py) y cada pocos minutos se asegura de que
existan la rotacion de HOY y la de MANANA. Como la de manana ya esta creada
antes de que acabe el dia, la tienda cambia exactamente a las 00:00 sin
depender de que el script despierte justo a esa hora; y si el script estuvo
apagado, al volver crea lo que falte.

Las fechas se calculan en Postgres con la zona horaria SHOP_TZ (por defecto
America/Mexico_City), asi que no importa la hora de la maquina donde corra.

Uso:
    python rotation.py                     -> deja corriendo la rotacion
    python rotation.py --una-vez           -> crea lo que falte y termina
    python rotation.py --recalcular-stats  -> llena total_stats con la suma
                                              real de stats desde PokeAPI
"""
import os
import random
import sys
import time

import psycopg2
import requests
import schedule
from dotenv import load_dotenv

load_dotenv()

ZONA_HORARIA = os.getenv("SHOP_TZ", "America/Mexico_City")

PROBABILIDAD_SHINY = 0.05
STOCK_SHINY = 3
LIMITE_POR_USUARIO = 1
REVISAR_CADA_MINUTOS = 10

# Cada rotacion trae Pokemon de todos los niveles para que la tienda quede
# balanceada: siempre hay algo barato y siempre hay algo para ahorrar.
#   (nombre, stats minimos, stats maximos, cuantos salen, stock)
NIVELES = [
    ("comun",      0,   399, 2, 10),
    ("intermedio", 400, 499, 2, 8),
    ("fuerte",     500, 579, 1, 5),
    ("elite",      580, 999, 1, 3),   # pseudo-legendarios y legendarios
]

# Formula de precio (ver precio_tienda)
STATS_MIN = 180      # los mas debiles (Sunkern, Wishiwashi...)
STATS_MAX = 720      # Arceus
PRECIO_MIN = 100
PRECIO_MAX = 1500
CURVA = 1.6          # > 1: los debiles suben poco y los fuertes un poco mas
MULTIPLICADOR_SHINY = 2.5
VARIACION_DIARIA = 0.05  # +-5%


def precio_base(total_stats):
    """
    Precio de un Pokemon segun sus stats, sin shiny ni variacion.

        t      = (total_stats - 180) / (720 - 180)     -> 0 a 1
        precio = 100 + 1400 * t ^ 1.6                  -> 100 a 1,500

    Es una curva suave con piso y techo: el mas debil cuesta 100 y el mas
    fuerte 1,500 (15 veces mas, antes eran 36). La potencia 1.6 hace que
    subir de stats valga mas entre los fuertes, sin dispararse:

        total_stats  ejemplo      precio   dias de recompensas (400/dia)
        200          Magikarp        110   < 1
        320          Pikachu         260   < 1
        405          Ivysaur         440   ~ 1
        534          Charizard       810   ~ 2
        600          Dragonite     1,040   ~ 2.5
        680          Mewtwo        1,340   ~ 3.5
        720          Arceus        1,500   ~ 4
    """
    t = (total_stats - STATS_MIN) / (STATS_MAX - STATS_MIN)
    t = min(max(t, 0.0), 1.0)
    return PRECIO_MIN + (PRECIO_MAX - PRECIO_MIN) * t ** CURVA


def precio_tienda(total_stats, es_shiny):
    """
    Precio con el que aparece un Pokemon en la Daily Shop:
    precio_base, x2.5 si es shiny, +-5% al azar para que no siempre cueste
    igual, redondeado a multiplos de 10.
    """
    precio = precio_base(total_stats)
    if es_shiny:
        precio *= MULTIPLICADOR_SHINY
    precio *= random.uniform(1 - VARIACION_DIARIA, 1 + VARIACION_DIARIA)
    return max(PRECIO_MIN, int(round(precio / 10)) * 10)


def conectar():
    return psycopg2.connect(
        host=os.getenv("DB_HOST"),
        port=os.getenv("DB_PORT"),
        dbname=os.getenv("DB_NAME"),
        user=os.getenv("DB_USER"),
        password=os.getenv("DB_PASSWORD"),
    )


def asegurar_rotacion(conexion, dias_desde_hoy):
    """Crea la rotacion del dia indicado (0 = hoy, 1 = manana) si no existe."""
    with conexion.cursor() as cursor:
        cursor.execute(
            """
            SELECT (date_trunc('day', now() AT TIME ZONE %(tz)s)
                      + make_interval(days => %(d)s))     AT TIME ZONE %(tz)s,
                   (date_trunc('day', now() AT TIME ZONE %(tz)s)
                      + make_interval(days => %(d)s + 1)) AT TIME ZONE %(tz)s
            """,
            {"tz": ZONA_HORARIA, "d": dias_desde_hoy},
        )
        inicio, fin = cursor.fetchone()

        cursor.execute(
            """
            SELECT 1 FROM rotacion_tienda
             WHERE tstzrange(fecha_inicio, fecha_fin) && tstzrange(%s, %s)
            """,
            (inicio, fin),
        )
        if cursor.fetchone():
            return

        # Se eligen Pokemon de cada nivel (ver NIVELES), sin repetir los de
        # la rotacion anterior. Lista de (id_pokemon, total_stats, stock)
        elegidos = []
        for nombre, stats_min, stats_max, cantidad, stock in NIVELES:
            cursor.execute(
                """
                SELECT p.id_pokemon, p.total_stats
                  FROM pokemon p
                 WHERE p.total_stats BETWEEN %s AND %s
                   AND p.id_pokemon NOT IN (
                         SELECT t.id_pokemon
                           FROM tienda_diaria t
                           JOIN rotacion_tienda r ON r.id_rotacion = t.id_rotacion
                          WHERE r.fecha_fin = %s)
                 ORDER BY random()
                 LIMIT %s
                """,
                (stats_min, stats_max, inicio, cantidad),
            )
            filas = cursor.fetchall()
            if len(filas) < cantidad:
                print(f"Aviso: solo hay {len(filas)} Pokemon de nivel {nombre}")
            elegidos += [(id_pokemon, total_stats, stock) for id_pokemon, total_stats in filas]

        if not elegidos:
            print("No hay Pokemon con total_stats en la tabla pokemon, no se creo la rotacion")
            conexion.rollback()
            return

        cursor.execute(
            "INSERT INTO rotacion_tienda (fecha_inicio, fecha_fin) VALUES (%s, %s) RETURNING id_rotacion",
            (inicio, fin),
        )
        id_rotacion = cursor.fetchone()[0]

        for id_pokemon, total_stats, stock in elegidos:
            es_shiny = random.random() < PROBABILIDAD_SHINY
            cursor.execute(
                """
                INSERT INTO tienda_diaria (id_rotacion, id_pokemon, es_shiny, precio, stock, limite_por_usuario)
                VALUES (%s, %s, %s, %s, %s, %s)
                """,
                (
                    id_rotacion,
                    id_pokemon,
                    es_shiny,
                    precio_tienda(total_stats, es_shiny),
                    min(stock, STOCK_SHINY) if es_shiny else stock,
                    LIMITE_POR_USUARIO,
                ),
            )

    conexion.commit()
    print(f"Rotacion {id_rotacion} creada: {inicio} -> {fin} ({len(elegidos)} articulos)")


def revisar_rotaciones():
    """Devuelve True si todo salio bien (para que GitHub Actions marque el error)."""
    try:
        conexion = conectar()
    except psycopg2.Error as error:
        print("Error al conectar:", error)
        return False

    try:
        asegurar_rotacion(conexion, 0)
        asegurar_rotacion(conexion, 1)
        return True
    except psycopg2.Error as error:
        conexion.rollback()
        print("Error al crear la rotacion:", error)
        return False
    finally:
        conexion.close()


def recalcular_stats():
    """
    total_stats se habia llenado con stats[0] (solo el HP). La formula del
    precio necesita la suma de los 6 stats, asi que esto la corrige.
    """
    url = "https://pokeapi.co/api/v2/pokemon/"
    conexion = conectar()
    with conexion.cursor() as cursor:
        cursor.execute("SELECT id_pokemon FROM pokemon ORDER BY id_pokemon")
        ids = [fila[0] for fila in cursor.fetchall()]

        for id_pokemon in ids:
            respuesta = requests.get(url + str(id_pokemon), timeout=10)
            if respuesta.status_code != 200:
                print(f"Error al obtener datos del Pokemon con ID {id_pokemon}: {respuesta.status_code}")
                continue
            datos = respuesta.json()
            total = sum(stat["base_stat"] for stat in datos["stats"])
            cursor.execute(
                "UPDATE pokemon SET total_stats = %s WHERE id_pokemon = %s",
                (total, id_pokemon),
            )
            conexion.commit()
            print(f"{id_pokemon} {datos['name']}: {total}")

    conexion.close()


if __name__ == "__main__":
    if "--recalcular-stats" in sys.argv:
        recalcular_stats()
    elif "--una-vez" in sys.argv:
        sys.exit(0 if revisar_rotaciones() else 1)
    else:
        revisar_rotaciones()
        schedule.every(REVISAR_CADA_MINUTOS).minutes.do(revisar_rotaciones)
        schedule.every().day.at("00:00").do(revisar_rotaciones)
        while True:
            schedule.run_pending()
            time.sleep(30)
