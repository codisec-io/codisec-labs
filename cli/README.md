# codisec — CLI

CLI que roda os labs de AppSec/DevSecOps/DevOps da Codisec **localmente**,
no Docker do próprio usuário. Ela fala só com `labs.codisec.com.br`
(catálogo estático, leitura pública) e com o Docker local da máquina;
nunca com nenhum backend nosso. Ver `docs/ARCHITECTURE.md` na raiz do
repo para o desenho completo.

## Por que Go, não Python+PyInstaller

1. **Cross-compilação nativa.** `GOOS=windows GOARCH=amd64 go build` gera
   os 5 binários-alvo (linux/amd64, linux/arm64, darwin/amd64,
   darwin/arm64, windows/amd64) a partir de um único runner Ubuntu no
   GitHub Actions. PyInstaller não faz cross-compilação — precisaria de
   um runner por sistema operacional, workflow mais caro e mais lento.
2. **SDK oficial do Docker em Go** (`github.com/docker/docker/client`,
   o mesmo usado pelo `docker` CLI de verdade) dá acesso direto à Docker
   Engine API: pull com progresso, `ContainerCreate` com
   `PortBindings`, `ContainerExecAttach` com TTY real pra terminal
   interativo — sem precisar fazer *shell-out* pro binário `docker` (que
   o usuário talvez nem tenha no PATH, só o Docker Desktop).
3. **Binário único estático**, sem runtime a instalar — combina com o
   modelo de `install.sh`/`install.ps1` baixando um único arquivo.

## Comandos

```
codisec lab list                    # lista todos os labs do catálogo
codisec lab info <id>                # descrição + tasks de um lab
codisec lab start <id>               # sobe o container e abre um terminal nele
codisec lab validate <id> <task-id>  # roda as checagens de uma task: [ok]/[falhou] + resumo
codisec lab hint <id> [task-id]      # próxima pista (nível 1 → 3) do passo pendente
codisec lab stop <id>                # derruba e remove o container
codisec lab reset <id>               # recria o container do zero (estado inicial)
codisec completion bash|zsh          # script de autocompletar (slugs e ids de passo)
```

`start`, `validate`, `stop` e `reset` exigem Docker instalado e rodando
na máquina (Docker Desktop, no Windows/macOS). A imagem do lab só é
baixada se ainda não existir localmente — uma imagem com a mesma tag
construída na sua máquina (`make labs`) é usada como está.

### Dentro do terminal do lab

O mesmo binário é copiado para `/usr/local/bin/codisec` de toda imagem
de lab. Lá dentro:

- `validate` roda as checagens direto no container, lendo o `lab.json`
  que a CLI do host monta só-leitura em `/etc/codisec` (só checagens —
  sem teoria, passos ou pistas);
- `reset` refaz só o setup do estado inicial (o container não consegue
  recriar a si mesmo);
- `start`, `stop` e `hint` explicam que precisam rodar na máquina do aluno.

### Estado guardado

- Passos validados: marcadores em `/var/lib/codisec/` **dentro** do
  container (somem com ele). `hint` sem task-id usa o primeiro passo sem
  marcador.
- Pistas já reveladas: `~/.codisec/pistas.json` na máquina do aluno.

## Estrutura

```
cli/
  main.go
  cmd/                 comandos cobra (list, info, start, validate, hint, stop, reset)
  internal/catalog/     busca catalog.json e labs/<id>.json em labs.codisec.com.br
  internal/labspec/     structs que espelham labs/schema.json (+ Check.Passed)
  internal/validator/   roda as checagens e imprime [ok]/[falhou] + resumo
  internal/inlab/       modo "dentro do container" (validate/reset locais)
  internal/labstate/    lab.json montado só-leitura em /etc/codisec
  internal/progress/    passos validados (no container) e pistas vistas (~/.codisec)
  internal/dockerrun/   toda a interação com o Docker local
```

### Por que a origem do catálogo é fixa em código

`internal/catalog.Client` sempre aponta pra `https://labs.codisec.com.br` —
de propósito, não existe flag nem variável de ambiente pra trocar isso.
Se existisse, alguém poderia induzir um usuário a rodar `codisec lab
start --catalog-url=...` (ou setar uma env var) apontando pra um
catálogo malicioso, que poderia mandar a CLI baixar/rodar qualquer
imagem Docker. Ver `docs/SECURITY.md`.

Isso não impede testar: `catalog.Client` tem um campo `BaseURL`
exportado que os testes preenchem com um `httptest.Server` local — só
os comandos em `cmd/*.go` (o que o binário final expõe) usam
`catalog.NewClient()`, que sempre aponta pra produção.

## Testando localmente

```bash
go build -o codisec .
go test ./...                          # inclui testes de integração reais
                                        # contra o Docker local (pulados
                                        # automaticamente se não houver
                                        # Docker disponível)
```

Para testar a CLI contra o catálogo **local** (labs editados e ainda
não publicados), use o build de desenvolvimento:

```bash
make cli-dev                                   # dist/codisec-dev-linux-amd64
node site/scripts/build-catalog.mjs            # gera site/public/*.json
python3 -m http.server 4321 -d site/public     # serve o catálogo local
./dist/codisec-dev-linux-amd64 lab reset <id>
```

A URL local entra só nesse alvo, por `-ldflags -X` (não existe flag nem
variável de ambiente em tempo de execução); o binário avisa em todo
comando que é de desenvolvimento. O release (goreleaser) nunca define
essa variável e continua preso a `labs.codisec.com.br`.

Testes dos validadores de todos os labs contra containers reais (estado
inicial falha / estado resolvido passa): `make test-validators` na raiz.

## Release

Ver `.goreleaser.yml` — build multi-plataforma disparado por tag
(`v*.*.*`) via `.github/workflows/release-cli.yml`.
