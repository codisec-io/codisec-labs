// Confere a compatibilidade com CLIs antigas no JSON publicado
// (site/public/labs/<id>.json, gerado por `npm run catalog`): para cada
// passo no formato novo, roda validation.command exatamente como a CLI
// antiga roda (`sh -c <command>`) e exige exit 1 com o aviso de
// atualização; error_message (o que a CLI antiga imprime) também é o
// aviso; failure_message guarda a mensagem real do lab.yaml.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { existsSync, readdirSync, readFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { load as loadYaml } from 'js-yaml';
import { INSTALL_URL, UPDATE_NOTICE } from './legacy-compat.mjs';

const SITE = join(dirname(fileURLToPath(import.meta.url)), '..');
const LABS = join(SITE, '..', 'labs');
const JSON_DIR = join(SITE, 'public', 'labs');

const ids = readdirSync(LABS).filter((d) => existsSync(join(LABS, d, 'lab.yaml')))
  .filter((d) => loadYaml(readFileSync(join(LABS, d, 'lab.yaml'), 'utf-8')).publicado !== false)
  .sort();

for (const id of ids) {
  const yaml = loadYaml(readFileSync(join(LABS, id, 'lab.yaml'), 'utf-8'));
  const file = join(JSON_DIR, `${id}.json`);
  test(`${id}: JSON publicado existe`, () => assert.ok(existsSync(file), `${file} — rode npm run catalog`));
  if (!existsSync(file)) continue;
  const published = JSON.parse(readFileSync(file, 'utf-8'));

  for (const task of published.tasks) {
    const original = yaml.tasks.find((t) => t.id === task.id).validation;
    if (!original.checks) continue;
    test(`${id} / ${task.id}: CLI antiga recebe aviso de atualização e exit 1`, () => {
      const r = spawnSync('sh', ['-c', task.validation.command], { encoding: 'utf-8' });
      assert.equal(r.status, 1, 'o command legado precisa sair com 1');
      assert.ok((r.stdout + r.stderr).includes(INSTALL_URL), `saída sem a URL de instalação: ${r.stdout}${r.stderr}`);
      assert.equal(task.validation.error_message, UPDATE_NOTICE);
      assert.equal(task.validation.failure_message, original.error_message);
      assert.deepEqual(task.validation.checks, original.checks, 'checks precisam chegar intactos para a CLI nova');
    });
  }
}
