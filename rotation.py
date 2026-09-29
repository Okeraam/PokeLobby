import requests
import psycopg2
import os 
from dotenv import load_dotenv
import schedule
import time

load_dotenv()

try:
    conexion = psycopg2.connect(
        host=os.getenv("DB_HOST"),
        port=os.getenv("DB_PORT"),
        dbname=os.getenv("DB_NAME"),
        user=os.getenv("DB_USER"),
        password=os.getenv("DB_PASSWORD")
    )
    cursor = conexion.cursor()
    

except psycopg2.Error as error:
    print("Error al conectar: ")
    print(error)

url = "https://pokeapi.co/api/v2/pokemon/"

for i in range(1, 807):
    respuesta = requests.get(url + str(i), timeout=10)
    datos = respuesta.json()
    if respuesta.status_code == 200:
        cursor.execute(
            "INSERT INTO pokemon (nombre_poke, total_stats, sprite_url, spriteshiny_url) VALUES (%s, %s, %s, %s)",
            (datos["name"], datos["stats"][0]["base_stat"], datos["sprites"]["front_default"], datos["sprites"]["front_shiny"])
        )
    else:
        print(f"Error al obtener datos del Pokémon con ID {i}: {respuesta.status_code}")
        break
    conexion.commit()

conexion.close()
