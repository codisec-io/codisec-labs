#!/usr/bin/env python3
"""
Testa o tamanho INICIAL do terminal aberto por `codisec lab start`.

Abre a CLI num PTY de tamanho conhecido, espera o primeiro prompt e
digita `stty size` como PRIMEIRA linha — sem nenhum redimensionamento
antes. O container precisa responder exatamente o tamanho do PTY.

Roda em dois modos:
  - normal: a CLI negocia a API com o daemon (ConsoleSize no exec);
  - DOCKER_API_VERSION=1.41: o cliente do Docker omite ConsoleSize
    (só existe a partir da 1.42), simulando um daemon que não aplica o
    tamanho inicial — o caso visto na máquina de um usuário ("0 0" no
    primeiro `stty size`, tamanho certo só depois de redimensionar).

Usa o build de desenvolvimento (`make cli-dev`) e serve o catálogo
local (site/public, gerado por `node site/scripts/build-catalog.mjs`).

Uso: python3 scripts/test_terminal_size.py [lab-id]
"""
from __future__ import annotations

import fcntl
import os
import pty
import re
import select
import struct
import subprocess
import sys
import termios
import time
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
CLI = ROOT / "dist" / "codisec-dev-linux-amd64"
LAB = sys.argv[1] if len(sys.argv) > 1 else "devsecops-secrets-detection"
ROWS, COLS = 37, 113  # tamanho incomum de propósito: não coincide com padrão nenhum
ANSI = re.compile(rb"\x1b\[[0-9;?]*[a-zA-Z]")


def read_until(fd: int, pattern: re.Pattern, timeout: float) -> bytes:
    buf, t0 = b"", time.time()
    while time.time() - t0 < timeout:
        r, _, _ = select.select([fd], [], [], 0.05)
        if not r:
            continue
        try:
            chunk = os.read(fd, 65536)
        except OSError:
            break
        buf += chunk
        if pattern.search(ANSI.sub(b"", buf)):
            break
    return ANSI.sub(b"", buf)


def first_stty(env_extra: dict[str, str]) -> str:
    subprocess.run(["docker", "rm", "-f", f"codisec-lab-{LAB}"], capture_output=True)
    pid, fd = pty.fork()
    if pid == 0:
        os.environ.update(env_extra)
        os.environ["TERM"] = "xterm-256color"
        os.environ["HOME"] = os.environ.get("CODISEC_TEST_HOME", os.environ["HOME"])
        os.execv(str(CLI), [str(CLI), "lab", "start", LAB, "--yes"])
    # O tamanho é definido ANTES de a CLI abrir o terminal do lab e nunca
    # mais muda: nenhum SIGWINCH durante o teste.
    fcntl.ioctl(fd, termios.TIOCSWINSZ, struct.pack("HHHH", ROWS, COLS, 0, 0))
    try:
        out = read_until(fd, re.compile(rb"[#$] $"), 120)
        if not re.search(rb"[#$] $", out):
            return f"(sem prompt: {out[-200:]!r})"
        os.write(fd, b"stty size\r")
        out = read_until(fd, re.compile(rb"stty size\r?\n\r?(.*)\r?\n"), 15)
        m = re.search(rb"stty size\r?\n\r?([^\r\n]*)", out)
        os.write(fd, b"exit\r")
        read_until(fd, re.compile(rb"$^"), 2)
        return m.group(1).decode().strip() if m else f"(sem resposta: {out[-200:]!r})"
    finally:
        try:
            os.kill(pid, 9)
        except ProcessLookupError:
            pass
        os.waitpid(pid, 0)
        subprocess.run(["docker", "rm", "-f", f"codisec-lab-{LAB}"], capture_output=True)


def main() -> int:
    if not CLI.exists():
        print(f"{CLI} não existe — rode `make cli-dev`.", file=sys.stderr)
        return 2
    subprocess.run(["node", "site/scripts/build-catalog.mjs"], cwd=ROOT, capture_output=True)
    server = subprocess.Popen([sys.executable, "-m", "http.server", "4321", "-d", str(ROOT / "site" / "public")],
                              stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    try:
        time.sleep(1)
        expected = f"{ROWS} {COLS}"
        ok = True
        for label, env in (("API negociada", {}), ("DOCKER_API_VERSION=1.41 (sem ConsoleSize)", {"DOCKER_API_VERSION": "1.41"})):
            got = first_stty(env)
            passed = got == expected
            ok &= passed
            print(f"{'ok ' if passed else 'FALHOU'}  {label}: primeiro `stty size` = {got!r} (esperado {expected!r})")
        return 0 if ok else 1
    finally:
        server.terminate()


if __name__ == "__main__":
    sys.exit(main())
