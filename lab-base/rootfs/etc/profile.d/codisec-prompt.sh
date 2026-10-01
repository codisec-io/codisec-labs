# Prompt e ambiente padrão dos labs Codisec — instalado por
# lab-base/install-base.sh em todas as imagens (Debian e Alpine).
# Carregado por /etc/profile (shell de login) e por /etc/bash.bashrc ou
# /etc/bash/bashrc (bash interativo sem login, que é o que o
# `codisec lab start` abre via docker exec).

export EDITOR=nano
export VISUAL=nano

# Daqui pra baixo só faz sentido em bash interativo.
[ -n "${BASH_VERSION-}" ] || return 0
case $- in *i*) ;; *) return 0 ;; esac

# usuário@host em âmbar negrito (256 cores: 214 ≈ --amber #E8A33D;
# negrito é só reforço visual) e caminho em ciano (80 ≈ --cyan #4FC3D9),
# na paleta do portal. Desenhado para terminal de FUNDO ESCURO — em
# fundo claro o contraste fica baixo (ver lab-base/README.md). Todo
# código de cor fica dentro de \[ \] — sem isso o readline conta os
# bytes de escape como caracteres visíveis e sobrescreve o prompt ao
# quebrar a linha.
PS1='\[\e[1;38;5;214m\]\u@\h\[\e[0m\]:\[\e[38;5;80m\]\w\[\e[0m\]\$ '

# Reajusta COLUMNS/LINES depois de cada comando se o terminal mudar de
# tamanho (padrão no bash 5, explícito aqui por garantia).
shopt -s checkwinsize

# Labs Docker-in-Docker: o terminal pode abrir antes do dockerd interno
# terminar de subir. Em vez de deixar o primeiro `docker ...` falhar sem
# explicação, espera aqui com aviso — o estado vem do próprio `docker
# info`, não de um arquivo de flag.
if [ -f /usr/local/lib/codisec/aguarda-docker ] && ! docker info >/dev/null 2>&1; then
  printf 'Aguardando o Docker interno do lab ficar pronto (pode levar até 60 segundos)'
  _codisec_t=0
  while ! docker info >/dev/null 2>&1 && [ "$_codisec_t" -lt 60 ]; do
    printf '.'
    sleep 1
    _codisec_t=$((_codisec_t + 1))
  done
  if docker info >/dev/null 2>&1; then
    printf ' pronto.\n'
  else
    printf '\nO Docker interno ainda não respondeu. Veja o motivo em /var/log/dockerd.log\n'
  fi
  unset _codisec_t
fi
