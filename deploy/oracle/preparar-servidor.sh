#!/usr/bin/env bash
# Se ejecuta UNA vez en el servidor nuevo de Oracle (Ubuntu 24.04, ARM):
# instala Docker, abre los puertos 80 y 443 en el firewall de Ubuntu y agrega memoria de intercambio.
set -euo pipefail

# Docker oficial (incluye docker compose)
if ! command -v docker >/dev/null; then
  curl -fsSL https://get.docker.com | sudo sh
fi
sudo usermod -aG docker "$USER"

# Las imágenes de Ubuntu de Oracle traen iptables cerrado salvo SSH: se abren 80 (HTTP) y 443 (HTTPS).
sudo apt-get install -y iptables-persistent >/dev/null
for p in 80 443; do
  sudo iptables -C INPUT -p tcp --dport "$p" -j ACCEPT 2>/dev/null || \
    sudo iptables -I INPUT 5 -m state --state NEW -p tcp --dport "$p" -j ACCEPT
done
sudo netfilter-persistent save

# 2 GB de swap para que construir la web nunca se quede sin memoria
if ! swapon --show | grep -q /swapfile; then
  sudo fallocate -l 2G /swapfile
  sudo chmod 600 /swapfile
  sudo mkswap /swapfile
  sudo swapon /swapfile
  echo '/swapfile swap swap defaults 0 0' | sudo tee -a /etc/fstab
fi

# Copia de seguridad diaria de la base a las 3:15 a. m. (hora del servidor)
cron="15 3 * * * $HOME/vendigo/deploy/oracle/respaldo.sh >> $HOME/respaldos/registro.log 2>&1"
mkdir -p "$HOME/respaldos"
( crontab -l 2>/dev/null | grep -v respaldo.sh; echo "$cron" ) | crontab -

echo "Listo. Cierra la sesión SSH y vuelve a entrar para usar docker sin sudo."
