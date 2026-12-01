# Despliegue de VendiGo

**Mismo código, distinta configuración.** La web y la API son contenedores Docker y todo lo que cambia entre un lugar y otro son las variables de entorno. Por eso mudarse de Render a AWS no obliga a cambiar código.

## Plan en dos fases

| Fase | Cuándo | Dónde corre | Costo aprox. | Guía |
|---|---|---|---|---|
| **1. Validación** (ahora) | Pre-tesis y demostraciones | Render (web y API) + Neon (base de datos) + Amazon S3 (fotos) | S/ 0 + centavos de S3 + SMS | [`render/`](render/README.md) |
| **2. Producción** | Con usuarios reales y presupuesto | AWS: EC2 (web y API) + Amazon RDS (base de datos) + Amazon S3 (fotos) | ≈ US$ 28/mes + SMS | [`aws/`](aws/README.md) |

Las fotos ya están en Amazon S3 desde la fase 1, así que esa parte no se muda.

## Las tres partes de VendiGo

```
 Usuario ──▶ FRONTEND (web/, Next.js) ──▶ BACKEND (api/, Go) ──▶ BASE DE DATOS (PostgreSQL)
                                              ├─▶ Fotos (Amazon S3)
                                              └─▶ Gemini (IA) · Gmail (correos) · Twilio (SMS)
```

Se despliegan de atrás hacia adelante: **base de datos → backend → frontend**. El backend crea las tablas solo al arrancar (migraciones).

## Archivos de esta carpeta

| Archivo | Para qué |
|---|---|
| [`variables.md`](variables.md) | **Todas** las variables en una tabla: qué es cada una, de dónde sacarla y si es secreta |
| [`render/README.md`](render/README.md) | Fase 1, paso a paso. Usa [`../render.yaml`](../render.yaml) (Render lo exige en la raíz) |
| [`aws/README.md`](aws/README.md) | Fase 2, paso a paso, y cómo mudarse desde Render |
| [`demo-local.md`](demo-local.md) | Respaldo para presentar: VendiGo en tu computadora con un enlace público |

## Reglas que no cambian
- Los secretos (claves, tokens, contraseñas) **nunca** van en GitHub: se escriben en el panel de Render o en el `.env` del servidor.
- `ENCRYPTION_KEY` se guarda también en un gestor de contraseñas: sin ella no se pueden leer los datos cifrados.
- Cada plataforma con una alerta de gasto (AWS Budgets) antes de usarla.
