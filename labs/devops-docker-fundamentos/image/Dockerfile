# Imagem do lab devops-docker-fundamentos — publicada em
# ghcr.io/codisec-io/lab-docker-fundamentos
#
# ATENÇÃO: este lab exige requires_privileged: true no lab.yaml. A CLI
# deve avisar o usuário e pedir confirmação antes de rodar este container
# com --privileged (ver docs/SECURITY.md do projeto — decisão já tomada
# e documentada: dind isolado, não socket mount do host).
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

RUN mkdir -p /app/exemplo
COPY exemplo/Dockerfile /app/exemplo/Dockerfile

COPY entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh

WORKDIR /app

ENTRYPOINT ["/entrypoint.sh"]
