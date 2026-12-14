# PokeLobby

notas para que no se me olvide porque estoy medio wey y si pasa mucho tiempo que no le muevo se me olvida:
acuerdate que el html/template del go requiere de plantillas como lo dice, las cuales obviamente estan todas en la carpeta
de templates, una vez con la plantilla creada, se hace como un html normal con sus estilos (obviamente yo no hice nada del frontend)
y con el main.go las renderizas, siempre que creas una nueva plantilla, se tiene que crear solo si es requerido una estructura con los 
datos que vas a necesitar para dicha plantilla, por ejemplo, el PageData que tiene muchos campos que corresponden a informacion que se 
tiene que renderizar junto con el html para que carguen las cosas donde haya codigo de go en la plantilla. Como son varias plantillas 
las que se utilizan que requieren de un mismo layout es que esta la variable templates como un map. En el pagefiles van los nombres que 
luego se iran a renderizar y hasta ahorita todas las plantillas funcionan con la funcion init() unico para todas y con la funcion render()
como su nombre lo dice, se encarga de renderizar los layouts y se usa la variable del princpio y como devuelve dos resultados pues tiene 
asignados dos variables para ver si no da error. Ya las funciones que son independientes entre cada plantilla son las handler que en pocas
palabras se encargan de las peticiones del usuario y renderizar datos de la pagina. Ya en la funcion main del programa esta el mux que es 
como un router del servidor. De momento es todo gg

## Cómo correrlo en local

```
go run ./main
```

Abre http://localhost:8080. Necesita el `.env` en la raíz con `DB_HOST`, `DB_PORT`, `DB_NAME`, `DB_USER`,
`DB_PASSWORD` y `SUPABASE_SERVICE_KEY` (para subir fotos de perfil).

## Estructura

```
app/        todo el código del sitio (handlers, sesiones, base de datos…)
main/       arranque local (go run ./main)
api/        entrada para Vercel
web/        templates/, static/ y resources/ (web/embed.go los mete dentro del ejecutable)
db/         esquema y migraciones de Supabase
rotation.py rotación de la Daily Shop (la corre GitHub Actions)
```

## Despliegue en Vercel

Vercel corre `api/index.go` como función serverless y `vercel.json` le manda todas las rutas.
Variables de entorno en Vercel (Settings → Environment Variables):

| Variable | Valor |
|---|---|
| `DB_HOST` | `aws-0-ca-central-1.pooler.supabase.com` |
| `DB_PORT` | `6543` (Transaction Pooler, el adecuado para serverless) |
| `DB_NAME` | `postgres` |
| `DB_USER` | `postgres.<ref del proyecto>` |
| `DB_PASSWORD` | la contraseña de la base |
| `SUPABASE_SERVICE_KEY` | la service_role / secret key de Supabase |
