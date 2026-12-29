# Alvos de build da Codisec. Go roda sempre dentro de um container
# golang com versão fixa (a mesma do cli/go.mod) — não precisa de Go
# instalado na máquina.

GO_IMAGE   := golang:1.27.1-bookworm
REGISTRY   := ghcr.io/codisec-io
GO_RUN     := docker run --rm -v "$(CURDIR)/cli":/src -w /src -v codisec-gomod:/go/pkg/mod -v codisec-gocache:/root/.cache/go-build $(GO_IMAGE)

# Labs que usam a base Debian e os que usam docker:dind (Alpine) + camada.
LABS_DEBIAN := appsec-idor-api appsec-jwt-alg-none appsec-ssrf-basics appsec-xss-reflexivo \
               devops-ansible-fundamentos devsecops-iac-terraform-tfsec \
               devsecops-sast-semgrep devsecops-secrets-detection
LABS_DIND   := devops-cicd-local-com-act devops-docker-fundamentos devsecops-container-scan-trivy

.PHONY: cli-test cli-linux cli-dev base labs test-validators test-terminal

## cli-test: go vet + go test (os testes de integração usam o Docker local)
cli-test:
	docker run --rm -v "$(CURDIR)/cli":/src -w /src -v codisec-gomod:/go/pkg/mod -v codisec-gocache:/root/.cache/go-build \
	  -v /var/run/docker.sock:/var/run/docker.sock $(GO_IMAGE) sh -c 'go vet ./... && go test -count=1 ./...'

## cli-linux: binário estático da CLI para linux/amd64 e linux/arm64 em dist/
cli-linux:
	mkdir -p dist
	for arch in amd64 arm64; do \
	  docker run --rm -v "$(CURDIR)/cli":/src -v "$(CURDIR)/dist":/dist -w /src \
	    -v codisec-gomod:/go/pkg/mod -v codisec-gocache:/root/.cache/go-build \
	    -e CGO_ENABLED=0 -e GOOS=linux -e GOARCH=$$arch $(GO_IMAGE) \
	    sh -c "go build -trimpath -ldflags '-s -w' -o /dist/codisec-linux-$$arch . && chown $$(id -u):$$(id -g) /dist/codisec-linux-$$arch" || exit 1; \
	done

## cli-dev: CLI de DESENVOLVIMENTO (linux/amd64) que lê o catálogo do site local
##          (`cd site && npm run dev`, porta 4321) em vez de labs.codisec.com.br.
##          A URL entra só aqui, por -ldflags; o release nunca a define.
DEV_CATALOG ?= http://localhost:4321
cli-dev:
	mkdir -p dist
	docker run --rm -v "$(CURDIR)/cli":/src -v "$(CURDIR)/dist":/dist -w /src \
	  -v codisec-gomod:/go/pkg/mod -v codisec-gocache:/root/.cache/go-build \
	  -e CGO_ENABLED=0 -e GOOS=linux -e GOARCH=amd64 $(GO_IMAGE) \
	  sh -c "go build -trimpath -ldflags '-s -w -X github.com/codisec-io/codisec-labs/cli/internal/catalog.devBaseURL=$(DEV_CATALOG)' -o /dist/codisec-dev-linux-amd64 . && chown $$(id -u):$$(id -g) /dist/codisec-dev-linux-amd64"

## test-validators: suíte dos validadores (inicial falha / resolvido passa) contra as imagens locais
test-validators: cli-linux
	python3 scripts/test_lab_validators.py

## test-terminal: `stty size` correto na PRIMEIRA linha do `lab start`, com e sem ConsoleSize
test-terminal: cli-dev
	python3 scripts/test_terminal_size.py

## base: camada comum (lab-base-layer) e base Debian (lab-base-debian), arquitetura local
base:
	docker build -f lab-base/Dockerfile --target layer  -t $(REGISTRY)/lab-base-layer:latest .
	docker build -f lab-base/Dockerfile --target debian -t $(REGISTRY)/lab-base-debian:latest .

## labs: rebuilda as imagens dos labs (depois de `make base`), com a tag do lab.yaml
labs: base
	@for lab in $(LABS_DEBIAN) $(LABS_DIND); do \
	  img=$$(sed -n 's/^image: *//p' labs/$$lab/lab.yaml | sed 's/@sha256:.*/:latest/'); \
	  echo "==> $$lab ($$img)"; \
	  docker build -t "$$img" labs/$$lab/image || exit 1; \
	done
