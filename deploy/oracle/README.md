# Despliegue de VendiGo en Oracle Cloud (gratis)

Todo VendiGo en **un solo servidor Always Free** de Oracle. Costo mensual: **S/ 0**. Solo se pagan los SMS de Twilio.

```
Navegador ──HTTPS──▶ Servidor Oracle (Ubuntu ARM, Always Free)
                       ├─ Caddy    → certificados HTTPS automáticos (único servicio abierto a internet)
                       ├─ web      → Next.js
                       ├─ api      → Go ──▶ Gemini (IA) · Gmail (correos) · Twilio (SMS)
                       ├─ worker   → tareas cada minuto (envíos de 7 días, bandeja de SMS)
                       ├─ db       → PostgreSQL 16 (solo red interna)
                       └─ storage  → MinIO, compatible con S3 (fotos y documentos)
```

- **Dominio gratis:** `sslip.io` convierte la IP en dominio. Por ejemplo, la IP `129.151.10.20` da `129-151-10-20.sslip.io`. Las fotos usan `archivos.129-151-10-20.sslip.io`.
- **Seguridad:** solo se abren los puertos 80/443 (Caddy) y 22 (SSH). La base y MinIO no tienen puertos públicos.
- **Respaldos:** cada día a las 3:15 a. m. se guarda una copia de la base en `~/respaldos` (últimos 14 días).
- Las migraciones corren solas cuando arranca la API. Los buckets de fotos los crea la API.

---

## 1. Crear el servidor (Oracle Cloud)

1. **Compute → Instances → Create instance**.
2. **Name:** `vendigo`.
3. **Image:** *Change image* → **Canonical Ubuntu 24.04**.
4. **Shape:** *Change shape* → **Ampere** → `VM.Standard.A1.Flex`. Usa todo lo gratis: 2 OCPU y 12 GB de memoria. Debe decir *Always Free-eligible*.
   - Si sale **"Out of capacity"**, prueba otro *Availability domain* o baja a 1 OCPU / 6 GB. También puedes reintentar más tarde.
5. **Networking:** deja *Create new virtual cloud network* y **Assign a public IPv4 address**.
6. **SSH keys:** *Generate a key pair for me* → **Save private key**. Guarda el archivo `.key` (no lo subas a GitHub).
7. **Boot volume:** 50 GB, que está dentro de lo gratis.
8. **Create**. Cuando esté *Running*, copia la **Public IP address**.

### Abrir los puertos 80 y 443 en Oracle
Instance → *Subnet* → *Security Lists* → *Default Security List* → **Add Ingress Rules**:

| Source CIDR | IP Protocol | Destination Port |
|---|---|---|
| `0.0.0.0/0` | TCP | `80` |
| `0.0.0.0/0` | TCP | `443` |

## 2. Entrar al servidor

En tu Mac, desde la carpeta donde guardaste la llave:

```bash
chmod 400 ssh-key-*.key
ssh -i ssh-key-*.key ubuntu@IP_PUBLICA
```

## 3. Preparar e instalar (en el servidor)

```bash
git clone https://github.com/solanchveliz-dev/vendigo.git ~/vendigo
~/vendigo/deploy/oracle/preparar-servidor.sh
exit
```

Vuelve a entrar con `ssh` y crea la configuración:

```bash
cd ~/vendigo/deploy/oracle
cp .env.ejemplo .env
# genera al azar las contraseñas internas y los secretos (una sola vez) y los agrega al final del .env:
echo "POSTGRES_PASSWORD=$(openssl rand -hex 24)" >> .env
echo "MINIO_CLAVE=$(openssl rand -hex 24)" >> .env
echo "JWT_SECRET=$(openssl rand -base64 48 | tr -d '\n')" >> .env
echo "ENCRYPTION_KEY=$(openssl rand -base64 32)" >> .env
nano .env
```

En `nano`:
- Pon tu `DOMINIO` (IP con guiones + `.sslip.io`).
- No toques las 4 líneas generadas al final (`POSTGRES_PASSWORD`, `MINIO_CLAVE`, `JWT_SECRET`, `ENCRYPTION_KEY`).
- Completa `SMTP_CLAVE`, `TWILIO_SID`, `TWILIO_TOKEN` y `GEMINI_API_KEY`, con los mismos valores que tu `api/.env` local.
- Guarda con `Ctrl+O` y `Enter`, y sal con `Ctrl+X`.

⚠️ Copia `ENCRYPTION_KEY` a un lugar seguro, por ejemplo tu gestor de contraseñas. Sin ella no se pueden leer los datos cifrados.

Instala VendiGo (la primera vez tarda unos 10 minutos):

```bash
~/vendigo/deploy/oracle/desplegar.sh develop
```

Al terminar muestra `VendiGo listo … en https://TU-DOMINIO`. 🎉

### Crear el administrador
```bash
cd ~/vendigo/deploy/oracle
docker compose run --rm --entrypoint /app/admin -e ADMIN_PASSWORD='una-clave-larga' api \
  -nombre "Tu Nombre" -celular 9XXXXXXXX -email tu@correo.com
```

## 4. Google (ingreso con Google)
Google Cloud Console → Credenciales → tu ID de cliente OAuth → **URIs de redireccionamiento autorizados** → agrega:
`https://TU-DOMINIO/api/sesion/google/vuelta`

## Uso diario

| Para | Comando (en `~/vendigo/deploy/oracle`) |
|---|---|
| Actualizar con lo último de GitHub | `~/vendigo/deploy/oracle/desplegar.sh develop` |
| Ver registros de la API | `docker compose logs api --tail 50 -f` |
| Estado de los servicios | `docker compose ps` |
| Respaldo manual | `./respaldo.sh` |
| Restaurar un respaldo | `gunzip -c ~/respaldos/ARCHIVO.sql.gz \| docker compose exec -T db psql -U vendigo -d vendigo` |
| Reiniciar todo | `docker compose restart` |

## Si algo falla

- **La página no abre:** revisa las reglas 80/443 del paso 1 y `docker compose logs caddy`.
- **"API no respondió":** `docker compose logs api --tail 50`. Casi siempre falta un dato en `.env`; la API dice cuál al arrancar.
- **No suben las fotos:** abre `https://archivos.TU-DOMINIO`. Si da error de certificado, espera un minuto (Caddy lo está sacando) y revisa `docker compose logs caddy storage`.
