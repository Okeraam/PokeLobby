import requests
import psycopg2
import os 
from dotenv import load_dotenv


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
    
    conexion.close()

except psycopg2.Error as error:
    print("Error al conectar: ")
    print(error)

url = "https://pokeapi.co/api/v2/pokemon/"

for i in range(1, 151):
    respuesta = requests.get(url + str(i), timeout=10)
    datos = respuesta.json()
    if respuesta.status_code == 200:
        print(datos["name"], "y su estadisticas bases es", datos["stats"][0]["base_stat"])
    else:
        break