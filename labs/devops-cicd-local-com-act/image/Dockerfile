# Imagem do lab devops-cicd-local-com-act — publicada em
# ghcr.io/codisec-io/lab-act-cicd
#
# ATENÇÃO: `act` (nektos/act) precisa de um daemon Docker de verdade pra
# rodar os jobs do workflow como containers — mesma necessidade dos labs
# devops-docker-fundamentos e devsecops-container-scan-trivy. Este lab
# também precisa de requires_privileged: true no lab.yaml.
#
# TAMBÉM PRECISA DE INTERNET EM RUNTIME: o `act` baixa a imagem de
# runner (catthehacker/ubuntu:act-22.04, ~500MB+) na primeira execução,
# e o pip install do próprio workflow também busca pacotes do PyPI.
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

RUN apk add --no-cache git

# Instala o act via script oficial
RUN wget -qO- https://raw.githubusercontent.com/nektos/act/master/install.sh | bash -s -- -b /usr/local/bin

WORKDIR /app

COPY repo/ /app/repo/
RUN cp /app/repo/requirements.txt /app/repo/requirements.txt.vulnerable \
    && cp /app/repo/requirements.txt /app/repo/requirements.txt.original

# Inicializa um repositório git — act/actions/checkout esperam esse
# contexto mesmo rodando localmente. O remote "origin" é só um nome: o
# act nunca faz fetch dele, mas sem ele loga "unable to get git repo
# ... remote not found" no modo -v, o que confunde quem está
# diagnosticando o pipeline.
RUN cd /app/repo \
    && git init -q \
    && git config user.email "lab@codisec.com.br" \
    && git config user.name "Codisec Lab" \
    && git add . \
    && git commit -q -m "commit inicial" \
    && git remote add origin https://github.com/codisec-io/lab-act-exemplo.git

COPY entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh

ENTRYPOINT ["/entrypoint.sh"]
