"""Carrega e valida labs/<id>/lab.yaml contra labs/schema.json.

Usado por scripts/validate_lab_schema.py (relatório legível, gate de
CI em .github/workflows/validate-labs.yml). Não roda nada sozinho.

A geração do catalog.json (antes feita aqui em Python por
scripts/build_catalog.py) foi reescrita em Node —
site/scripts/build-catalog.mjs — porque rodava fora do pipeline de
instalação do site (`npm ci`) e quebrou o deploy na Cloudflare Pages,
que não tem Python configurado. Esta validação em Python continua
existindo só para o gate de CI de labs/, que é um workflow separado
com seu próprio `pip install` (ver scripts/requirements.txt).
"""
import json
from dataclasses import dataclass, field
from pathlib import Path

import yaml
from jsonschema import Draft7Validator

ROOT = Path(__file__).resolve().parent.parent
LABS_DIR = ROOT / "labs"
SCHEMA_PATH = LABS_DIR / "schema.json"


class _StrictLoader(yaml.SafeLoader):
    """SafeLoader que recusa chave duplicada. O PyYAML, por padrão,
    aceita e fica com a última — o js-yaml do build do site rejeita, e
    uma chave repetida (ex: dois `hints:` no mesmo passo) passaria aqui
    e quebraria o deploy."""


def _no_duplicates(loader, node, deep=False):
    seen = set()
    for key_node, _ in node.value:
        key = loader.construct_object(key_node, deep=deep)
        if key in seen:
            raise yaml.constructor.ConstructorError(
                None, None, f"chave duplicada: {key!r}", key_node.start_mark)
        seen.add(key)
    return loader.construct_mapping(node, deep)


_StrictLoader.add_constructor(yaml.resolver.BaseResolver.DEFAULT_MAPPING_TAG, _no_duplicates)


@dataclass
class LabResult:
    dir_name: str
    data: dict | None = None
    skipped: bool = False
    yaml_error: str | None = None
    schema_errors: list[str] = field(default_factory=list)
    id_mismatch: str | None = None

    @property
    def valid(self) -> bool:
        return (
            not self.skipped
            and self.data is not None
            and self.yaml_error is None
            and not self.schema_errors
            and self.id_mismatch is None
        )


def iter_lab_results():
    """Gera um LabResult por pasta em /labs, na ordem alfabética."""
    schema = json.loads(SCHEMA_PATH.read_text(encoding="utf-8"))
    validator = Draft7Validator(schema)

    lab_dirs = sorted(d for d in LABS_DIR.iterdir() if d.is_dir())
    for lab_dir in lab_dirs:
        lab_file = lab_dir / "lab.yaml"
        if not lab_file.exists():
            yield LabResult(dir_name=lab_dir.name, skipped=True)
            continue

        try:
            data = yaml.load(lab_file.read_text(encoding="utf-8"), Loader=_StrictLoader)
        except yaml.YAMLError as e:
            yield LabResult(dir_name=lab_dir.name, yaml_error=str(e))
            continue

        schema_errors = sorted(validator.iter_errors(data), key=lambda e: e.path)
        if schema_errors:
            messages = []
            for err in schema_errors:
                path = ".".join(str(p) for p in err.path) or "(raiz)"
                messages.append(f"[{path}] {err.message}")
            yield LabResult(dir_name=lab_dir.name, data=data, schema_errors=messages)
            continue

        if data["id"] != lab_dir.name:
            yield LabResult(
                dir_name=lab_dir.name,
                data=data,
                id_mismatch=(
                    f"campo 'id' ({data['id']}) precisa ser igual ao nome da "
                    f"pasta ({lab_dir.name})."
                ),
            )
            continue

        yield LabResult(dir_name=lab_dir.name, data=data)


def load_valid_labs() -> list[dict]:
    """Retorna só os labs válidos, cada dict com a chave extra '_dir'."""
    valid = []
    for r in iter_lab_results():
        if r.valid:
            lab = dict(r.data)
            lab["_dir"] = r.dir_name
            valid.append(lab)
    return valid
