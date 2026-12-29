# Imagem do lab devsecops-secrets-detection — publicada em
# ghcr.io/codisec-io/lab-gitleaks
FROM ghcr.io/codisec-io/lab-base-debian:latest
# Base comum: bash, nano, locale pt_BR.UTF-8, prompt padrão e o
# validador `codisec` em /usr/local/bin (ver lab-base/).

RUN apt-get update && apt-get install -y --no-install-recommends \
        git \
        curl \
        ca-certificates \
    && rm -rf /var/lib/apt/lists/*

# Instala o gitleaks (binário estático, sem dependências)
# TARGETARCH (amd64/arm64) vem do BuildKit; o release do gitleaks chama
# amd64 de "x64".
# Sem valor padrão: um "=amd64" aqui venceria o valor real do BuildKit e a
# imagem ARM sairia com o binário de Intel.
ARG TARGETARCH
RUN arch=$([ "$TARGETARCH" = amd64 ] && echo x64 || echo "$TARGETARCH") \
    && curl -fsSL -o /tmp/gitleaks.tar.gz \
        "https://github.com/gitleaks/gitleaks/releases/download/v8.30.1/gitleaks_8.30.1_linux_${arch}.tar.gz" \
    && tar -xzf /tmp/gitleaks.tar.gz -C /usr/local/bin gitleaks \
    && chmod +x /usr/local/bin/gitleaks \
    && rm /tmp/gitleaks.tar.gz \
    && gitleaks version

WORKDIR /app

COPY setup-repo.sh /tmp/setup-repo.sh
RUN chmod +x /tmp/setup-repo.sh && /tmp/setup-repo.sh && rm /tmp/setup-repo.sh

CMD ["tail", "-f", "/dev/null"]
