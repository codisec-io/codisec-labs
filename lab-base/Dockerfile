# Camada comum de terminal dos labs Codisec (FASE 1 da padronização).
#
# Contexto de build: RAIZ do repositório (precisa de cli/ e lab-base/).
# Ver lab-base/README.md e os alvos `base-*` do Makefile da raiz.
#
# Alvos:
#   layer  → imagem "scratch" só com arquivos (codisec + prompt +
#            install-base.sh). Os labs Alpine/DinD fazem
#            `COPY --from=ghcr.io/codisec-io/lab-base-layer / /`.
#   debian → base dos labs não-DinD (python:3.11-slim-bookworm + camada).

# Binário único, estático (CGO_ENABLED=0): o mesmo arquivo roda em
# Debian (glibc) e Alpine (musl). TARGETARCH vem do buildx (amd64/arm64).
FROM --platform=$BUILDPLATFORM golang:1.27.1-bookworm AS cli-build
ARG TARGETOS=linux
ARG TARGETARCH
WORKDIR /src
COPY cli/go.mod cli/go.sum ./
RUN go mod download
COPY cli/ ./
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags "-s -w" -o /out/codisec .

FROM scratch AS layer
COPY --from=cli-build /out/codisec /usr/local/bin/codisec
COPY lab-base/rootfs/ /

FROM python:3.11-slim-bookworm AS debian
COPY --from=layer / /
RUN chmod 0755 /usr/local/bin/codisec /usr/local/lib/codisec/install-base.sh \
    && /usr/local/lib/codisec/install-base.sh
ENV LANG=pt_BR.UTF-8 \
    LC_ALL=pt_BR.UTF-8 \
    EDITOR=nano \
    VISUAL=nano
