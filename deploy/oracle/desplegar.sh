#!/usr/bin/env bash
# Instala o actualiza VendiGo en el servidor: trae la rama, reconstruye y reinicia.
# Las migraciones de la base corren solas al arrancar la API.
# Uso: ./deploy/oracle/desplegar.sh [rama]   (por defecto develop)
set -euo pipefail
cd "$(dirname "$0")/../.."

rama="${1:-develop}"
if [ ! -f deploy/oracle/.env ]; then
  echo "Falta deploy/oracle/.env (cp deploy/oracle/.env.ejemplo deploy/oracle/.env y complétalo)." >&2
  exit 1
fi

git fetch --quiet origin "$rama"
git checkout --quiet "$rama"
git reset --quiet --hard "origin/$rama"

cd deploy/oracle
docker compose build
docker compose up -d --remove-orphans
docker image prune -f >/dev/null

for i in $(seq 1 45); do
  if docker compose exec -T web wget -qO- http://api:8080/salud >/dev/null 2>&1; then
    echo "VendiGo listo ($(git rev-parse --short HEAD)) en https://$(grep '^DOMINIO=' .env | cut -d= -f2)"
    exit 0
  fi
  sleep 2
done
echo "La API no respondió. Revisa: cd deploy/oracle && docker compose logs api --tail 50" >&2
exit 1
