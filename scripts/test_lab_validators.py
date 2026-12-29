#!/usr/bin/env python3
"""
Testa os validadores de todos os labs contra containers reais.

Para cada lab e cada passo (task), na ordem do lab.yaml:
  (a) estado inicial do passo — os passos anteriores já resolvidos, este
      não — `codisec lab validate <lab> <passo>` precisa FALHAR, com a
      mensagem de erro do passo;
  (b) cada solução RUIM (`bad` em labs/<lab>/tests/solucao.yaml) aplicada
      a partir do estado inicial precisa FALHAR; cada solução ALTERNATIVA
      válida (`alternatives`) precisa PASSAR. Cada uma tem `undo`, e a
      suíte confere que o undo voltou ao estado inicial;
  (c) aplica a solução real do passo e o validador precisa PASSAR.
Com todos os passos resolvidos, roda `codisec lab reset <lab>` dentro do
lab (recovery.reset_command) e TODOS os passos precisam voltar a falhar.

O validador roda exatamente como o aluno rodaria dentro do lab: o
binário `codisec` atual (dist/codisec-linux-<arch>, gerado por
`make cli-linux`) montado em /usr/local/bin, lendo o lab.json gerado a
partir do lab.yaml local e montado só-leitura em /etc/codisec. As
imagens usadas são as locais (tag do campo image do lab.yaml) — rode
`make labs` antes se mudou alguma imagem.

Uso:
  python3 scripts/test_lab_validators.py                 # todos os labs
  python3 scripts/test_lab_validators.py appsec-idor-api # só alguns
  python3 scripts/test_lab_validators.py --jobs 2

Sai com código 1 se qualquer célula ficar vermelha.
"""
from __future__ import annotations

import argparse
import json
import platform
import re
import subprocess
import sys
import tempfile
import time
from concurrent.futures import ThreadPoolExecutor
from dataclasses import dataclass, field
from pathlib import Path

import yaml

ROOT = Path(__file__).resolve().parent.parent
LABS_DIR = ROOT / "labs"
ARCH = {"x86_64": "amd64", "aarch64": "arm64", "arm64": "arm64"}[platform.machine()]
CLI_BIN = ROOT / "dist" / f"codisec-linux-{ARCH}"


@dataclass
class Case:
    """Uma variante aplicada a partir do estado inicial do passo."""
    name: str
    expect_pass: bool
    exit: int | None = None
    out: str = ""
    apply_out: str = ""
    undo_ok: bool = True
    undo_out: str = ""

    @property
    def ok(self) -> bool:
        passed = self.exit == 0 and "✓" in self.out
        failed = self.exit not in (None, 0) and "✗" in self.out
        return self.undo_ok and (passed if self.expect_pass else failed)


@dataclass
class StepResult:
    task: str
    initial_exit: int | None = None
    initial_out: str = ""
    solve_exit: int | None = None
    solve_out: str = ""
    solved_exit: int | None = None
    solved_out: str = ""
    bad: list[Case] = field(default_factory=list)
    alternatives: list[Case] = field(default_factory=list)
    after_reset_exit: int | None = None
    after_reset_out: str = ""

    @property
    def initial_fails(self) -> bool:
        return self.initial_exit not in (None, 0) and "✗" in self.initial_out

    @property
    def solved_passes(self) -> bool:
        return self.solved_exit == 0 and "✓" in self.solved_out

    @property
    def reset_fails(self) -> bool:
        return self.after_reset_exit not in (None, 0) and "✗" in self.after_reset_out

    @property
    def green(self) -> bool:
        return (self.initial_fails and self.solved_passes and self.reset_fails
                and all(c.ok for c in self.bad + self.alternatives))


@dataclass
class LabResult:
    lab: str
    steps: list[StepResult] = field(default_factory=list)
    error: str = ""
    reset_exit: int | None = None
    reset_out: str = ""


def sh(args: list[str], timeout: int = 900, input_: str | None = None) -> tuple[int, str]:
    try:
        p = subprocess.run(args, capture_output=True, text=True, timeout=timeout, input=input_)
        return p.returncode, p.stdout + p.stderr
    except subprocess.TimeoutExpired as e:
        out = (e.stdout or b"").decode() if isinstance(e.stdout, bytes) else (e.stdout or "")
        return 124, out + f"\n[timeout de {timeout}s]"


def checks_json(lab: dict) -> dict:
    """Espelha labspec.Lab.Checks() da CLI: só o necessário pra validar."""
    return {
        "id": lab["id"],
        "tasks": [{"id": t["id"], "title": t["title"], "validation": t["validation"]} for t in lab["tasks"]],
        "recovery": lab["recovery"],
    }


def hostname(lab: dict) -> str:
    if lab.get("hostname"):
        return lab["hostname"]
    short = lab["id"]
    for prefix in ("devsecops-", "devops-", "appsec-"):
        if short.startswith(prefix):
            short = short[len(prefix):]
            break
    return "lab-" + short.split("-")[0]


def run_lab(lab_id: str) -> LabResult:
    try:
        return _run_lab(lab_id)
    except Exception as e:  # um lab quebrado não derruba a suíte inteira
        return LabResult(lab_id, error=f"{type(e).__name__}: {e}")


def _run_lab(lab_id: str) -> LabResult:
    lab_dir = LABS_DIR / lab_id
    lab = yaml.safe_load((lab_dir / "lab.yaml").read_text(encoding="utf-8"))
    sol_file = lab_dir / "tests" / "solucao.yaml"
    res = LabResult(lab_id)
    if not sol_file.exists():
        res.error = f"sem {sol_file.relative_to(ROOT)}"
        return res
    sol = yaml.safe_load(sol_file.read_text(encoding="utf-8")) or {}

    name = f"codisec-test-{lab_id}"
    state = Path(tempfile.mkdtemp(prefix=f"codisec-test-{lab_id}-"))
    (state / "lab.json").write_text(json.dumps(checks_json(lab), ensure_ascii=False, indent=2))
    state.chmod(0o755)
    (state / "lab.json").chmod(0o644)

    sh(["docker", "rm", "-f", name])
    run = ["docker", "run", "-d", "--name", name, "--hostname", hostname(lab),
           "-v", f"{state}:/etc/codisec:ro", "-v", f"{CLI_BIN}:/usr/local/bin/codisec:ro"]
    if lab.get("requires_privileged"):
        run.append("--privileged")
    for cap in lab.get("required_capabilities") or []:
        run += ["--cap-add", cap]
    code, out = sh(run + [re.sub(r"@sha256:.*", ":latest", lab["image"])])
    if code != 0:
        res.error = f"docker run falhou: {out.strip()}"
        return res

    try:
        ready = sol.get("ready")
        if ready:
            deadline = time.time() + int(sol.get("ready_timeout", 120))
            while True:
                code, out = sh(["docker", "exec", name, "sh", "-c", ready], timeout=60)
                if code == 0:
                    break
                if time.time() > deadline:
                    res.error = f"lab não ficou pronto ({ready}): {out.strip()[-300:]}"
                    return res
                time.sleep(2)

        def apply(spec: dict) -> tuple[int, str]:
            """Copia files e roda solve (bash -e, em /app) dentro do container."""
            for src, dst in (spec.get("files") or {}).items():
                code, out = sh(["docker", "cp", str(lab_dir / src), f"{name}:{dst}"])
                if code != 0:
                    return code, out
            return sh(["docker", "exec", "-i", "-w", "/app", name, "bash", "-e", "-s"],
                      input_=spec.get("solve", "true"))

        def validate(tid: str) -> tuple[int, str]:
            return sh(["docker", "exec", name, "codisec", "lab", "validate", lab_id, tid])

        tasks_sol = sol.get("tasks") or {}
        for task in lab["tasks"]:
            tid = task["id"]
            step = StepResult(tid)
            res.steps.append(step)
            t_sol = tasks_sol.get(tid) or {}

            step.initial_exit, step.initial_out = validate(tid)

            # Variantes a partir do estado inicial do passo: soluções ruins
            # precisam FALHAR, alternativas válidas precisam PASSAR. O undo
            # volta ao estado inicial — conferido validando de novo.
            for kind, expect in (("bad", False), ("alternatives", True)):
                for spec in t_sol.get(kind) or []:
                    case = Case(spec["name"], expect)
                    _, case.apply_out = apply(spec)
                    case.exit, case.out = validate(tid)
                    _, case.undo_out = apply({"solve": spec.get("undo", "true")})
                    code, out = validate(tid)
                    case.undo_ok = code != 0
                    if not case.undo_ok:
                        case.undo_out += "\n[undo não voltou ao estado inicial]\n" + out
                    (step.bad if kind == "bad" else step.alternatives).append(case)

            step.solve_exit, step.solve_out = apply(t_sol)
            step.solved_exit, step.solved_out = validate(tid)

        # Reset dentro do lab (recovery.reset_command) com tudo resolvido:
        # todos os passos precisam voltar a falhar.
        res.reset_exit, res.reset_out = sh(["docker", "exec", name, "codisec", "lab", "reset", lab_id])
        for step in res.steps:
            step.after_reset_exit, step.after_reset_out = validate(step.task)
    finally:
        sh(["docker", "rm", "-f", name])
    return res


def cell(ok: bool) -> str:
    return "🟢 sim" if ok else "🔴 NÃO"


def cases_cell(cases: list[Case]) -> str:
    if not cases:
        return "—"
    good = sum(c.ok for c in cases)
    return f"{'🟢' if good == len(cases) else '🔴'} {good}/{len(cases)}"


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("labs", nargs="*")
    ap.add_argument("--jobs", type=int, default=4)
    ap.add_argument("--json", type=Path, help="grava o resultado detalhado neste arquivo")
    args = ap.parse_args()

    if not CLI_BIN.exists():
        print(f"{CLI_BIN} não existe — rode `make cli-linux` antes.", file=sys.stderr)
        return 2

    lab_ids = args.labs or sorted(p.parent.name for p in LABS_DIR.glob("*/lab.yaml"))
    with ThreadPoolExecutor(max_workers=args.jobs) as ex:
        results = list(ex.map(run_lab, lab_ids))

    all_green = True
    print("| lab | passo | inicial falha? | ruins falham? | alternativas passam? | resolvido passa? | reset volta a falhar? |")
    print("|---|---|---|---|---|---|---|")
    for r in results:
        if r.error:
            all_green = False
            print(f"| {r.lab} | — | 🔴 erro | | | | {r.error} |")
            continue
        for s in r.steps:
            all_green &= s.green
            print(f"| {r.lab} | {s.task} | {cell(s.initial_fails)} | {cases_cell(s.bad)} | "
                  f"{cases_cell(s.alternatives)} | {cell(s.solved_passes)} | {cell(s.reset_fails)} |")

    details = []
    for r in results:
        if r.reset_exit not in (None, 0):
            details.append(f"\n--- {r.lab} / reset (exit {r.reset_exit}): {r.reset_out.strip()[-400:]}")
        for s in r.steps:
            if s.green:
                continue
            lines = [f"\n--- {r.lab} / {s.task}"]
            if not s.initial_fails:
                lines.append(f"  inicial  (exit {s.initial_exit}): {s.initial_out.strip()[-400:]}")
            for c in s.bad + s.alternatives:
                if not c.ok:
                    lines.append(f"  {'alternativa' if c.expect_pass else 'ruim'} \"{c.name}\" (exit {c.exit}): "
                                 f"{c.out.strip()[-400:]}\n    aplicar: {c.apply_out.strip()[-300:]}\n    undo: {c.undo_out.strip()[-300:]}")
            if not s.solved_passes:
                lines.append(f"  solução  (exit {s.solve_exit}): {s.solve_out.strip()[-400:]}")
                lines.append(f"  resolvido(exit {s.solved_exit}): {s.solved_out.strip()[-400:]}")
            if not s.reset_fails:
                lines.append(f"  após reset (exit {s.after_reset_exit}): {s.after_reset_out.strip()[-400:]}")
            details.append("\n".join(lines))
    if details:
        print("\nDetalhes das células vermelhas:", *details, sep="\n")

    if args.json:
        from dataclasses import asdict
        args.json.write_text(json.dumps([asdict(r) for r in results], ensure_ascii=False, indent=2, default=str))
    return 0 if all_green else 1


if __name__ == "__main__":
    sys.exit(main())
