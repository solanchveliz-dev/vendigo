# Fase 2: todo en AWS (producción)

Para cuando VendiGo tenga usuarios reales y presupuesto. **El código es el mismo de la fase 1**: solo cambian el lugar donde corre y algunas variables.

```
Navegador ──HTTPS──▶ EC2 (Docker Compose)
                       ├─ Caddy  (certificado HTTPS automático)
                       ├─ web    (Next.js) ──▶ api (Go) ──▶ Amazon RDS PostgreSQL
                       ├─ api    ─────────────────────────▶ Amazon S3 · Gemini · Gmail · Twilio
                       └─ worker (tareas cada minuto: envíos de 7 días, bandeja de SMS)
```

| | Fase 1 (Render) | Fase 2 (AWS) |
|---|---|---|
| Frontend y backend | Render, gratis, se duermen | EC2, siempre encendidos |
| Base de datos | Neon | Amazon RDS (copias automáticas 7 días) |
| Fotos | Amazon S3 | **el mismo** Amazon S3 |
| Tareas programadas | dentro de la API (`TAREAS_EN_API=1`) | worker propio |
| Llaves de S3 | usuario IAM `vendigo-render` | rol de la instancia (sin llaves) |

Todo en la región **us-east-2 (Ohio)**, donde ya están los buckets. Los valores de cada variable están en [`../variables.md`](../variables.md).

---

## 1. Alerta de gasto
Billing → Budgets → presupuesto mensual de **US$ 35** con aviso al 80 % a tu correo.

## 2. Rol de la instancia (IAM)
1. IAM → Policies → Create policy → JSON → pega [`politica-rol-ec2.json`](politica-rol-ec2.json) → nombre `VendiGoServidor`.
2. IAM → Roles → Create role → AWS service → **EC2** → adjunta `VendiGoServidor` → nombre `VendiGoEC2`.

El rol solo puede tocar los dos buckets. Por eso en el servidor no hay llaves de S3.

## 3. Base de datos (Amazon RDS)
1. RDS → Create database → Standard create → **PostgreSQL 16**.
2. `db.t4g.micro` · 20 GB gp3 · sin autoescalado.
3. Identificador `vendigo-db`, usuario `vendigo`, contraseña larga.
4. **Public access: No**. Grupo de seguridad nuevo `vendigo-rds`.
5. Initial database name: `vendigo`. Backups automáticos: 7 días.

Copia el **Endpoint** para `DATABASE_URL`.

## 4. Servidor (Amazon EC2)
1. EC2 → Launch instance → **Amazon Linux 2023** · `t3.small` · disco 20 GB gp3.
2. Key pair `vendigo` (descarga el `.pem`; no lo subas a GitHub).
3. Grupo de seguridad `vendigo-web`: entrada **22** (tu IP), **80** y **443** desde `0.0.0.0/0`.
4. Advanced details → IAM instance profile → `VendiGoEC2`.
5. EC2 → Elastic IPs → Allocate → Associate a la instancia.
6. En el grupo `vendigo-rds` agrega entrada **5432** con origen `vendigo-web`.

**Dominio:** sin dominio propio sirve `sslip.io`: la IP `3.90.12.34` da `3-90-12-34.sslip.io`. Agrega ese dominio al CORS de los buckets ([`s3-cors.json`](s3-cors.json)).

## 5. Instalar VendiGo
```bash
ssh -i vendigo.pem ec2-user@<IP>
git clone https://github.com/solanchveliz-dev/vendigo.git ~/vendigo
bash ~/vendigo/deploy/aws/preparar-servidor.sh
exit   # vuelve a entrar para usar docker sin sudo
```

```bash
cd ~/vendigo
cp deploy/aws/.env.ejemplo deploy/aws/.env
nano deploy/aws/.env      # completa con la tabla de ../variables.md
./deploy/aws/desplegar.sh main
```

**Administrador:**
```bash
cd ~/vendigo/deploy/aws
docker compose run --rm -e ADMIN_PASSWORD='Una-Clave-Muy-Segura' --entrypoint /app/admin api \
  -nombre "Nombre Apellido" -celular 9XXXXXXXX -email admin@tuempresa.pe
```

## 6. Mudarse desde Render (sin cambiar código)
1. **Copiar los datos de Neon a RDS** (desde una máquina que llegue a las dos, por ejemplo el servidor EC2):
   ```bash
   pg_dump "<DATABASE_URL de Neon>" --no-owner --no-acl > vendigo.sql
   psql "<DATABASE_URL de RDS>" < vendigo.sql
   ```
2. **Usar la MISMA `ENCRYPTION_KEY`** que en Render. Con otra, los DNI y llaves guardados no se pueden leer.
3. **Fotos:** nada que mover, ya están en S3. Agrega el nuevo dominio al CORS de los buckets.
4. **Google:** agrega `https://<nuevo dominio>/api/sesion/google/vuelta` en Google Cloud.
5. Prueba el nuevo dominio. Cuando todo funcione, apaga los servicios de Render y borra la llave del usuario IAM `vendigo-render`.

## 7. Despliegue automático desde GitHub (opcional)
Repositorio → Settings → Secrets and variables → Actions:
- **Secrets:** `EC2_HOST` (IP elástica), `EC2_USUARIO` (`ec2-user`), `EC2_LLAVE_SSH` (contenido del `.pem`).
- **Variables:** `DESPLIEGUE_ACTIVO` = `1`.

Desde ahí, cada push a `main` despliega solo (`.github/workflows/desplegar.yml`).

## Operación diaria
```bash
cd ~/vendigo/deploy/aws
docker compose ps                    # estado
docker compose logs -f api worker    # registros en vivo
docker compose restart api           # reiniciar uno
```
Antes de un cambio grande: RDS → Actions → Take snapshot.

## Costo aproximado (sin capa gratuita)

| Servicio | Configuración | US$/mes |
|---|---|---|
| EC2 | t3.small, 20 GB | ≈ 17 |
| IP pública | 1 | ≈ 3,6 |
| RDS PostgreSQL | db.t4g.micro, 20 GB | ≈ 14 |
| S3 | pocos GB | < 1 |
| **Total** | | **≈ 35 + SMS de Twilio** |

Montos aproximados: confírmalos en la calculadora de AWS antes de empezar. Gemini y Gmail siguen siendo gratis.
