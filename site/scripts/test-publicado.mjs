// Labs com `publicado: false` no lab.yaml não podem aparecer em lugar
// nenhum do que é publicado: catalog.json, public/labs/<id>.json, página
// /labs/<id>/ nem links nas listagens (/labs/ e a home). Os demais labs
// precisam aparecer em todos. Rode depois de `npm run build`.
import { test } from 'node:test';
import { spawnSync } from 'node:child_process';
import assert from 'node:assert/strict';
import { existsSync, readdirSync, readFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { load as loadYaml } from 'js-yaml';

const SITE = join(dirname(fileURLToPath(import.meta.url)), '..');

// O teste precisa refletir o build PADRÃO: com a variável de revisão
// local ligada, ele não prova nada.
test('rodando sem CODISEC_INCLUIR_NAO_PUBLICADOS', () => {
  assert.notEqual(process.env.CODISEC_INCLUIR_NAO_PUBLICADOS, '1',
    'desligue CODISEC_INCLUIR_NAO_PUBLICADOS antes de rodar este teste');
});

// Regera o catálogo sem a variável (mesmo que o build anterior tenha
// sido local, com ela) — os checks de catalog.json/public abaixo valem
// para o comportamento padrão.
{
  const env = { ...process.env };
  delete env.CODISEC_INCLUIR_NAO_PUBLICADOS;
  const r = spawnSync(process.execPath, [join(SITE, 'scripts', 'build-catalog.mjs')], { env, encoding: 'utf-8' });
  if (r.status !== 0) throw new Error(`build-catalog falhou: ${r.stdout}${r.stderr}`);
}
const LABS = join(SITE, '..', 'labs');
const catalog = JSON.parse(readFileSync(join(SITE, 'public', 'catalog.json'), 'utf-8'));
const catalogIds = catalog.labs.map((l) => l.id);
const labsIndex = readFileSync(join(SITE, 'dist', 'labs', 'index.html'), 'utf-8');
const home = readFileSync(join(SITE, 'dist', 'index.html'), 'utf-8');

const labs = readdirSync(LABS)
  .filter((d) => existsSync(join(LABS, d, 'lab.yaml')))
  .map((d) => loadYaml(readFileSync(join(LABS, d, 'lab.yaml'), 'utf-8')));

test('há labs publicados e não publicados para comparar', () => {
  assert.ok(labs.some((l) => l.publicado === false), 'nenhum lab com publicado: false');
  assert.ok(labs.some((l) => l.publicado !== false), 'nenhum lab publicado');
});

test('catalog.json só conta os publicados', () => {
  assert.equal(catalog.total, labs.filter((l) => l.publicado !== false).length);
});

for (const lab of labs) {
  const hidden = lab.publicado === false;
  test(`${lab.id}: ${hidden ? 'NÃO aparece' : 'aparece'} no catálogo e no site`, () => {
    const where = {
      'catalog.json': catalogIds.includes(lab.id),
      'public/labs/<id>.json': existsSync(join(SITE, 'public', 'labs', `${lab.id}.json`)),
      'página /labs/<id>/': existsSync(join(SITE, 'dist', 'labs', lab.id, 'index.html')),
      'link em /labs/': labsIndex.includes(`/labs/${lab.id}`),
    };
    for (const [place, present] of Object.entries(where)) {
      assert.equal(present, !hidden, `${place}: ${present ? 'presente' : 'ausente'}`);
    }
    if (hidden) assert.ok(!home.includes(`/labs/${lab.id}`), 'link na home');
  });
}

// Um lab que sai do catálogo não pode deixar link nem comando órfão em
// nenhuma página (home, blog, terminal do hero).
test('nenhuma página aponta para um lab não publicado', () => {
  const dist = join(SITE, 'dist');
  const catalogo = JSON.parse(readFileSync(join(dist, 'catalog.json'), 'utf-8'));
  const publicados = new Set(catalogo.labs.map((l) => l.id));
  const orfaos = [];
  for (const f of readdirSync(dist, { recursive: true })) {
    if (!/\.(html|js)$/.test(f)) continue;
    const texto = readFileSync(join(dist, f), 'utf-8');
    for (const m of texto.matchAll(/href="\/labs\/([a-z0-9-]+)|codisec lab start ([a-z0-9-]+)/g)) {
      const id = m[1] ?? m[2];
      if (!publicados.has(id)) orfaos.push(`${f}: ${m[0]}`);
    }
  }
  assert.deepEqual(orfaos, []);
});
