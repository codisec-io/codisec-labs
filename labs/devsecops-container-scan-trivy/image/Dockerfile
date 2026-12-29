# Imagem do lab devsecops-container-scan-trivy — publicada em
# ghcr.io/codisec-io/lab-trivy-scan
#
# ATENÇÃO: assim como devops-docker-fundamentos, este lab precisa rodar
# Docker de verdade por dentro (o usuário builda uma imagem nova na
# task 3), então também exige requires_privileged: true no lab.yaml.
# Confirme se isso já está declarado — se não estiver, é o mesmo gap
# de segurança que já identificamos antes, só que num lab diferente.
FROM docker:24-dind

# Camada comum de terminal (bash, nano, prompt padrão, inputrc UTF-8 e o
# validador `codisec` em /usr/local/bin) — a mesma da base Debian, ver
# lab-base/. `aguarda-docker` faz o terminal esperar o dockerd interno
# subir, com aviso, antes do primeiro prompt.
COPY --from=ghcr.io/codisec-io/lab-base-layer:latest / /
RUN chmod 0755 /usr/local/bin/codisec /usr/local/lib/codisec/install-base.sh \
    && /usr/local/lib/codisec/install-base.sh \
    && touch /usr/local/lib/codisec/aguarda-docker
ENV LANG=pt_BR.UTF-8 \
    LC_ALL=pt_BR.UTF-8 \
    EDITOR=nano \
    VISUAL=nano

# Instala o trivy em versão fixa e confere o sha256 (do checksums.txt da
# release). Ao atualizar, troque a versão e os dois hashes, e rode a suíte.
# ca-certificates garante que o wget via HTTPS funcione — a base Alpine do
# docker:dind não vem com isso por padrão.
# Sem valor padrão: um "=amd64" aqui venceria o valor real do BuildKit e a
# imagem ARM sairia com o binário de Intel.
ARG TARGETARCH
RUN set -e; apk add --no-cache ca-certificates; \
    case "$TARGETARCH" in \
      amd64) arq=64bit; sha=c9504e6ff8184b91e8e7266c84ad8538f76347f1e5488e07cb083855883cd9a6 ;; \
      arm64) arq=ARM64; sha=fd74c0251b136a68532f1cdbe38c3a52c2da1b4f11b0b81f643babfbc36ca595 ;; \
      *) echo "arquitetura não suportada: $TARGETARCH"; exit 1 ;; \
    esac; \
    wget -qO /tmp/trivy.tar.gz "https://github.com/aquasecurity/trivy/releases/download/v0.77.0/trivy_0.77.0_Linux-${arq}.tar.gz"; \
    echo "$sha  /tmp/trivy.tar.gz" | sha256sum -c -; \
    tar -xzf /tmp/trivy.tar.gz -C /usr/local/bin trivy; \
    rm /tmp/trivy.tar.gz; trivy --version

WORKDIR /app

COPY Dockerfile.vulnerable-app /app/Dockerfile
COPY Dockerfile.vulnerable-app /app/Dockerfile.original

COPY entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh

ENTRYPOINT ["/entrypoint.sh"]
