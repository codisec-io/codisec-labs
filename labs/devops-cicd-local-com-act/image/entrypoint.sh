#!/bin/sh
set -e

# Saída do dockerd vai pra /var/log/dockerd.log — é lá que o aluno (e o
# aviso do prompt) olha se o Docker interno não subir.
dockerd-entrypoint.sh >/var/log/dockerd.log 2>&1 &

echo "Aguardando o daemon Docker ficar pronto..."
until docker info >/dev/null 2>&1; do
  sleep 1
done
echo "Docker daemon pronto."

tail -f /dev/null
