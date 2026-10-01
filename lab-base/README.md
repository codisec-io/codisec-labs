# lab-base — camada comum de terminal dos labs

Toda imagem de lab recebe a mesma camada:

| O quê | Onde |
|---|---|
| Prompt `usuário@host:caminho#` (âmbar negrito 256-cores 214 / ciano 80, códigos dentro de `\[ \]`) | `rootfs/etc/profile.d/codisec-prompt.sh`, carregado também pelo bashrc do sistema |
| `nano` como editor (`EDITOR`/`VISUAL`), sem `vi`/`vim` no PATH; `less` como paginador | `install-base.sh` |
| Locale `pt_BR.UTF-8` (`LANG`/`LC_ALL`) e `/etc/inputrc` com `convert-meta off` | `install-base.sh` + `ENV` do Dockerfile |
| Validador `codisec` em `/usr/local/bin` (binário Go estático, mesmo da CLI) | estágio `cli-build` do `Dockerfile` |

Dois sabores:

- **Debian** (8 labs não-DinD): `FROM ghcr.io/codisec-io/lab-base-debian`.
- **Alpine** (3 labs Docker-in-Docker, sobre `docker:dind`):
  `COPY --from=ghcr.io/codisec-io/lab-base-layer / /` + `install-base.sh`.

Build local: `make labs` na raiz (roda `make base` antes).

## Prompt: feito para fundo escuro

As cores (214 e 80, as mais próximas de `--amber` e `--cyan` na tabela
de 256 cores, suportada também pelo Terminal.app do macOS) foram
escolhidas para terminal de fundo escuro, como o do portal: contraste
9,4:1 e 10,1:1 sobre `#0D1B2A`. Em fundo branco o contraste cai para
~1,8:1 — nenhum âmbar/ciano da tabela de 256 cores passa de 3:1 ali. O
negrito em `usuário@host` é só reforço visual, não correção de
contraste. Não há variante para tema claro por enquanto.

## Teclado (ABNT2) e acentos

O terminal do lab é **local**: `codisec lab start` abre um `docker exec`
com TTY no terminal do próprio aluno. Quem traduz a tecla em caractere é
o sistema operacional do aluno — o layout ABNT2 vem de lá, não do
container. O que o container precisa garantir é não corromper os bytes
UTF-8 que chegam: locale UTF-8 e readline com `input-meta on`,
`output-meta on`, `convert-meta off`. Com isso `ação ç ~ ^` funcionam no
prompt e no `nano` (testado nos dois sabores).

## Tamanho do terminal

A CLI do host cria o exec com o tamanho real do terminal e repassa cada
redimensionamento (SIGWINCH; polling no Windows). Sem isso o pty do
container nasce 0x0, o bash assume 80 colunas e sobrescreve o prompt ao
quebrar comandos longos.
