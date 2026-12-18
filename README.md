# PokeLobby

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
