#!/bin/sh
# Camada comum de terminal dos labs Codisec — roda uma vez, no build da
# imagem, tanto em Debian (apt) quanto em Alpine (apk). Ver
# lab-base/Dockerfile e lab-base/README.md.
set -eu

if command -v apt-get >/dev/null 2>&1; then
  apt-get update
  apt-get install -y --no-install-recommends bash nano less locales
  sed -i 's/^# *\(pt_BR.UTF-8 UTF-8\)/\1/' /etc/locale.gen
  locale-gen
  # Editor do lab é o nano: vi/vim saem do caminho padrão.
  apt-get purge -y vim vim-tiny vim-runtime vim-common 2>/dev/null || true
  rm -rf /var/lib/apt/lists/*
  BASHRC=/etc/bash.bashrc
elif command -v apk >/dev/null 2>&1; then
  # musl é sempre UTF-8 — não há locale a gerar; LANG/LC_ALL vêm do
  # ENV do Dockerfile do lab.
  apk add --no-cache bash nano less
  BASHRC=/etc/bash/bashrc
else
  echo "install-base.sh: distro sem apt nem apk" >&2
  exit 1
fi

# vi do busybox (Alpine) ou alternativas que tenham sobrado (Debian).
rm -f /usr/bin/vi /usr/bin/vim /bin/vi /etc/alternatives/vi /etc/alternatives/vim

# bash interativo sem login (o que o `codisec lab start` abre) não lê
# /etc/profile.d — carrega o prompt explicitamente.
mkdir -p "$(dirname "$BASHRC")"
printf '\n# Codisec: prompt e ambiente padrão dos labs\n. /etc/profile.d/codisec-prompt.sh\n' >> "$BASHRC"

# Acentos, ç, ~ e ^ (teclado ABNT2) chegam como UTF-8 do terminal do
# aluno; o readline precisa tratá-los como caracteres, não como meta.
cat >> /etc/inputrc <<'EOF'

# Codisec: entrada/saída de 8 bits (UTF-8) sem conversão para Meta
set input-meta on
set output-meta on
set convert-meta off
EOF

# Passos de observação pedem para salvar a saída real do programa aqui
# (ex: `curl ... | tee /app/evidencias/recon.json`); o validador confere
# o conteúdo contra o sistema.
mkdir -p /app/evidencias

# Marca que este binário `codisec` está rodando dentro de um lab (ver
# cli/internal/inlab).
touch /usr/local/lib/codisec/dentro-do-lab
