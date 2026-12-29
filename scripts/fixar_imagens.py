#!/usr/bin/env python3
"""Fixa a imagem de cada lab pelo digest publicado no GHCR.

Uso (na raiz do repositório): python3 scripts/fixar_imagens.py COMMIT lab [lab ...]

COMMIT é o hash completo do commit usado como tag por publicar-imagem.yml.
Lê o registro direto, sem login e sem Docker. Só grava se TODOS os labs
derem certo e tiverem imagem para amd64 e arm64.
"""
import hashlib
import json
import os
import re
import sys
import urllib.error
import urllib.request
from pathlib import Path

REGISTRO = os.environ.get("CODISEC_REGISTRO", "https://ghcr.io")
TIPOS = ("application/vnd.oci.image.index.v1+json, "
         "application/vnd.docker.distribution.manifest.list.v2+json")


def baixar(url, **cabecalhos):
    with urllib.request.urlopen(urllib.request.Request(url, headers=cabecalhos), timeout=30) as r:
        return r.read()


def digest(repo, tag):
    token = json.loads(baixar(f"{REGISTRO}/token?scope=repository:{repo}:pull&service=ghcr.io"))["token"]
    corpo = baixar(f"{REGISTRO}/v2/{repo}/manifests/{tag}", Authorization=f"Bearer {token}", Accept=TIPOS)
    arqs = {m.get("platform", {}).get("architecture") for m in json.loads(corpo).get("manifests", [])}
    if not {"amd64", "arm64"} <= arqs:
        raise ValueError(f"faltam arquiteturas: achei {sorted(a for a in arqs if a) or 'nenhuma'}")
    # O digest é, por definição, o sha256 do manifesto.
    return "sha256:" + hashlib.sha256(corpo).hexdigest()


def main():
    if len(sys.argv) < 3 or not re.fullmatch(r"[0-9a-f]{40}", sys.argv[1]):
        sys.exit(__doc__)
    commit, labs = sys.argv[1], sys.argv[2:]
    novos, falhou = [], False
    for lab in labs:
        try:
            arq = Path("labs") / lab / "lab.yaml"
            texto = arq.read_text(encoding="utf-8")
            m = re.search(r"^image: *ghcr\.io/(codisec-io/lab-[a-z0-9-]+)[@:].*$", texto, re.M)
            if not m:
                raise ValueError("linha image: não encontrada ou fora de ghcr.io/codisec-io/")
            d = digest(m[1], commit)
            novos.append((arq, texto[:m.start()] + f"image: ghcr.io/{m[1]}@{d}" + texto[m.end():]))
            print(f"ok      {lab}  {d[:19]}…")
        except (OSError, ValueError, KeyError) as e:
            falhou = True
            print(f"FALHOU  {lab}: {e}")
    if falhou:
        sys.exit("Nada foi alterado.")
    for arq, texto in novos:
        arq.write_text(texto, encoding="utf-8")
    print(f"{len(novos)} labs fixados.")


if __name__ == "__main__":
    main()
