# Imagem do lab devops-ansible-fundamentos — publicada em
# ghcr.io/codisec-io/lab-ansible-fundamentos
#
# Base comum: bash, nano, locale pt_BR.UTF-8, prompt padrão e o
# validador `codisec` em /usr/local/bin (ver lab-base/).
FROM ghcr.io/codisec-io/lab-base-debian:latest

# python3-apt: o módulo apt/package do Ansible roda no python3 do
# Debian (/usr/bin/python3), que é o interpretador que o Ansible
# descobre sozinho no host gerenciado.
RUN apt-get update && apt-get install -y --no-install-recommends \
        curl \
        python3-apt

# IMPORTANTE: ao contrário dos outros labs, aqui NÃO limpamos
# /var/lib/apt/lists/* — o exercício instala um pacote novo (htop) em
# runtime via Ansible, e sem o índice do apt cacheado isso falha com
# "No package matching 'htop' is available", mesmo com internet
# disponível. O ganho de espaço não compensa quebrar o propósito do lab.

RUN pip install --no-cache-dir "ansible-core==2.17.*"

WORKDIR /app

COPY inventory.ini /app/inventory.ini

CMD ["tail", "-f", "/dev/null"]
