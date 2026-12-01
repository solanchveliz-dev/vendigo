# Fase 1: Render + Neon + Amazon S3

| Parte | Dónde | Costo |
|---|---|---|
| Frontend (`web/`) | Render, servicio `vendigo-web` | gratis |
| Backend (`api/`) | Render, servicio `vendigo-api` | gratis |
| Base de datos | Neon | gratis (1 GB, no vence) |
| Fotos | Amazon S3 (`vendigo-publico-veliz`, `vendigo-privado-veliz`, us-east-2) | centavos al mes |

Lo que hay que saber del plan gratis:
- **Render se duerme** tras 15 minutos sin visitas y tarda cerca de 1 minuto en despertar.
- **No hay worker**: con `TAREAS_EN_API=1` la API hace las tareas programadas mientras está despierta.
- **La IP real del visitante** llega a la API gracias a `PROXY_CLAVE`, que Render genera y comparte entre los dos servicios.

Los valores de cada variable están en [`../variables.md`](../variables.md).

---

## 1. Base de datos: Neon
1. **neon.com** → Sign up → **Continue with GitHub**.
2. Proyecto `vendigo`, región **AWS US East 2 (Ohio)**, solo con *Postgres database*. Render y las fotos también están en Ohio.
3. **Connect** → desactiva *Connection pooling* → copia la cadena. Es `DATABASE_URL`.

## 2. Fotos: Amazon S3 (los buckets ya existen)
1. **Usuario solo para VendiGo.** IAM → Usuarios → Crear usuario `vendigo-render`, sin acceso a la consola. Agrégale una política en línea con [`politica-s3.json`](politica-s3.json): solo puede leer y escribir en los dos buckets.
2. **Llave del usuario.** Credenciales de seguridad → Crear clave de acceso → *Aplicación que se ejecuta fuera de AWS*. Son `S3_ACCESS_KEY` y `S3_SECRET_KEY`; la secreta se muestra una sola vez.
3. **CORS** en cada bucket (Permisos → CORS) → pega [`s3-cors.json`](s3-cors.json). Así la web puede subir fotos.
4. **Alerta de gasto.** Billing → Budgets → presupuesto de **US$ 1** con aviso a tu correo.

## 3. Llave de cifrado (en tu Mac)
```bash
openssl rand -base64 32
```
Es `ENCRYPTION_KEY`. Guárdala también en un gestor de contraseñas.

## 4. Frontend y backend: Render
1. **render.com** → Get Started → **GitHub**.
2. **New → Blueprint** → repositorio `solanchveliz-dev/vendigo`, rama `develop`. Render lee [`render.yaml`](../../render.yaml) y prepara los dos servicios.
3. Completa lo que pide (ver [`../variables.md`](../variables.md)): `WEB_URL`, `API_URL`, `DATABASE_URL`, `ENCRYPTION_KEY`, `S3_ACCESS_KEY`, `S3_SECRET_KEY`, `SMTP_CLAVE`, `TWILIO_SID`, `TWILIO_TOKEN` y `GEMINI_API_KEY`. Google y Mercado Pago pueden quedar vacíos (sin Mercado Pago, los planes de pago no se pueden comprar).
4. **Apply**. La primera construcción tarda unos 10 minutos.

Si Render le pone otro nombre a un servicio (por ejemplo `vendigo-web-x1y2`), corrige `WEB_URL`, `API_URL` y el CORS de S3.

## 5. Comprobar
- `https://vendigo-api.onrender.com/salud` → `{"estado":"ok"}`
- `https://vendigo-web.onrender.com` → VendiGo. Publica un producto con foto para probar S3.

## 6. Administrador (desde tu Mac)
Render gratis no tiene consola; se crea contra la base de Neon:
```bash
cd ~/Documents/vendigo/api
DATABASE_URL='<cadena de Neon>' ADMIN_PASSWORD='una-clave-larga' \
  go run ./cmd/admin -nombre "Tu Nombre" -celular 9XXXXXXXX -email tu@correo.com
```

## Antes de presentar
5 a 10 minutos antes abre `https://vendigo-api.onrender.com/salud` hasta ver `{"estado":"ok"}`, y luego la web. Lleva como respaldo la [demo local](../demo-local.md).

## Actualizar
Cada `git push` a `develop` vuelve a desplegar los dos servicios solos.
