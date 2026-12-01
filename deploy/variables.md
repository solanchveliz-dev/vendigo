# Variables de entorno de VendiGo

Una sola lista para todos los despliegues. Las marcadas con 🔒 son **secretas**: nunca van en GitHub ni en capturas.

- **Render (fase 1):** se escriben en el panel de cada servicio (Environment). Las fijas ya vienen en `render.yaml`.
- **AWS (fase 2):** van en `deploy/aws/.env` en el servidor.
- **Local:** van en `api/.env` (plantilla: `api/.env.example`).

## Básicas

| Variable | Qué es | Ejemplo / de dónde sale |
|---|---|---|
| `APP_ENV` | Entorno | `produccion` (en tu Mac: `dev`) |
| `WEB_URL` | Dirección pública del frontend | `https://vendigo-web.onrender.com` |
| `API_URL` | Dirección del backend, **solo la usa el frontend** | `https://vendigo-api.onrender.com` (en AWS: `http://api:8080`) |
| `PORT` | Puerto de la API | lo pone la plataforma; local `8080` |

## Base de datos

| Variable | Qué es | Ejemplo / de dónde sale |
|---|---|---|
| `DATABASE_URL` 🔒 | Conexión a PostgreSQL | Neon → Connect (sin pooling), termina en `?sslmode=require`. En AWS: el endpoint de RDS |

## Seguridad

| Variable | Qué es | Ejemplo / de dónde sale |
|---|---|---|
| `JWT_SECRET` 🔒 | Firma las sesiones | `openssl rand -base64 48` (Render la genera sola) |
| `ENCRYPTION_KEY` 🔒 | Cifra DNI y llaves guardadas. **Si se pierde, esos datos no se recuperan** | `openssl rand -base64 32` |
| `PROXY_CLAVE` 🔒 | Clave que comparten frontend y backend para enviar la IP real del visitante. **La misma en los dos** | Render la genera sola. En AWS no hace falta |

## Fotos (Amazon S3)

| Variable | Qué es | Ejemplo / de dónde sale |
|---|---|---|
| `S3_REGION` | Región de los buckets | `us-east-2` |
| `S3_BUCKET_PUBLICO` | Fotos de productos y logos | `vendigo-publico-veliz` |
| `S3_BUCKET_PRIVADO` | DNI, boletas, comprobantes | `vendigo-privado-veliz` |
| `MEDIA_PUBLIC_URL` | Dirección pública de las fotos | `https://vendigo-publico-veliz.s3.us-east-2.amazonaws.com` |
| `S3_ACCESS_KEY` 🔒 | Llave del usuario IAM `vendigo-render` | IAM → usuario → Credenciales. En EC2 no hace falta: usa el rol |
| `S3_SECRET_KEY` 🔒 | Su clave secreta | se muestra una sola vez al crear la llave |
| `S3_ENDPOINT` | Solo para MinIO (local) | vacío con Amazon S3 |

## Mensajes (códigos, avisos y seguimiento)

| Variable | Qué es | Ejemplo / de dónde sale |
|---|---|---|
| `OTP_CANAL` | Por dónde salen los códigos | `sms`, `correo` o `log` (solo pruebas) |
| `SMTP_HOST`, `SMTP_PUERTO` | Servidor de correo | `smtp.gmail.com`, `587` |
| `SMTP_USUARIO` | Cuenta que envía | `vendigoaplicacion@gmail.com` |
| `SMTP_CLAVE` 🔒 | Contraseña de aplicación de Gmail | myaccount.google.com/apppasswords |
| `SMS_PROVEEDOR` | Quién envía los SMS | `twilio` |
| `TWILIO_SID` 🔒, `TWILIO_TOKEN` 🔒 | Credenciales de Twilio | console.twilio.com → Account Info |
| `TWILIO_DESDE` | Número que envía | `+15303593420` |

## Inteligencia artificial

| Variable | Qué es | Ejemplo / de dónde sale |
|---|---|---|
| `IA_PROVEEDOR` | Proveedor de IA | `gemini` (también `bedrock` o `simulado`) |
| `GEMINI_API_KEY` 🔒 | Clave de Gemini | aistudio.google.com → Get API key |
| `IA_MODELO` | Modelo | vacío = `gemini-3.1-flash-lite` |

## Tareas programadas

| Variable | Qué es | Ejemplo |
|---|---|---|
| `TAREAS_EN_API` | La API hace las tareas del worker (cuando no hay worker) | `1` en Render; vacío en AWS (hay worker) |

## Opcionales (vacías = desactivadas)

| Variable | Qué es | De dónde sale |
|---|---|---|
| `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` 🔒 | Botón "Continuar con Google" | Google Cloud → Credenciales. URI de redirección: `<WEB_URL>/api/sesion/google/vuelta` |
| `MP_CLIENT_ID`, `MP_CLIENT_SECRET` 🔒, `MP_WEBHOOK_SECRET` 🔒, `MP_PRUEBA` | Mercado Pago | Panel de desarrolladores de Mercado Pago. Con `MP_CLIENT_ID`, la clave de webhooks es obligatoria |
| `MP_VENDIGO_ACCESS_TOKEN` 🔒 | Cobros de VendiGo (planes, ventas extra, impulsos, créditos de IA) con la cuenta de Mercado Pago de VendiGo | Mercado Pago Developers → Tus integraciones → tu aplicación → Credenciales de prueba → Access Token. Nunca el de producción durante las pruebas |
| `MP_WEBHOOK_SECRET` 🔒 | Valida que los avisos vienen de Mercado Pago | Tu aplicación → Webhooks → Clave secreta. Sin ella, todo aviso se rechaza y el pago se confirma al volver (consultando la API) |
| `DEMO_COMPRADOR` | Panel que simula al comprador (solo demostración) | `0` en uso real |
