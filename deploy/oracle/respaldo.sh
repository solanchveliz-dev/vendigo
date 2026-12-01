#!/usr/bin/env bash
# Copia de seguridad de la base de datos (la ejecuta cron cada día). Guarda los últimos 14 días en ~/respaldos.
# Restaurar: gunzip -c ~/respaldos/vendigo-FECHA.sql.gz | docker compose exec -T db psql -U vendigo -d vendigo
set -euo pipefail
cd "$(dirname "$0")"
mkdir -p "$HOME/respaldos"
archivo="$HOME/respaldos/vendigo-$(date +%Y%m%d-%H%M).sql.gz"
docker compose exec -T db pg_dump -U vendigo -d vendigo | gzip > "$archivo"
find "$HOME/respaldos" -name 'vendigo-*.sql.gz' -mtime +14 -delete
echo "$(date '+%F %T') respaldo listo: $archivo ($(du -h "$archivo" | cut -f1))"
