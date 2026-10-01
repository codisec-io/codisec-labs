// Testa as páginas dos labs já buildadas (site/dist/labs/<id>/index.html,
// gerado por `npm run build`) contra os labs/*/lab.yaml:
//   - blocos copiáveis de start, reset e hint na página do lab;
//   - em cada passo, o bloco copiável de validate com o comando exato e
//     as saídas esperadas de sucesso e de falha;
//   - nenhum texto de pista renderizado no HTML (pistas só na CLI).
// Uso: npm run build && npm run test:pages
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readdirSync, readFileSync, existsSync } from 'node:fs';
import { join, dirname } from 'node:path';
import { fileURLToPath } from 'node:url';
import { load as loadYaml } from 'js-yaml';

const SITE = join(dirname(fileURLToPath(import.meta.url)), '..');
const LABS = join(SITE, '..', 'labs');
const DIST = join(SITE, 'dist', 'labs');

// Atributos HTML escapam & < > " — normaliza pra comparar com o texto cru.
const unescape = (s) =>
  s.replaceAll('&lt;', '<').replaceAll('&gt;', '>').replaceAll('&quot;', '"')
    .replaceAll('&#39;', "'").replaceAll('&#x27;', "'").replaceAll('&amp;', '&');

const copyCommands = (html) =>
  [...html.matchAll(/class="copy-btn"[^>]*data-command="([^"]*)"/g)].map((m) => unescape(m[1]));

const labIds = readdirSync(LABS).filter((d) => existsSync(join(LABS, d, 'lab.yaml')))
  .filter((d) => loadYaml(readFileSync(join(LABS, d, 'lab.yaml'), 'utf-8')).publicado !== false)
  .sort();

test('existe pelo menos um lab', () => assert.ok(labIds.length > 0));

for (const id of labIds) {
  const lab = loadYaml(readFileSync(join(LABS, id, 'lab.yaml'), 'utf-8'));
  const page = join(DIST, id, 'index.html');

  test(`${id}: página gerada`, () => assert.ok(existsSync(page), `${page} não existe — rode npm run build`));
  if (!existsSync(page)) continue;
  const html = readFileSync(page, 'utf-8');
  const cmds = copyCommands(html);

  test(`${id}: nenhum Markdown de ênfase cru (** ou *texto*) na página`, () => {
    const visible = unescape(html.replace(/<script[\s\S]*?<\/script>|<style[\s\S]*?<\/style>|<[^>]+>/g, ' '));
    assert.ok(!/\*\*\S|\s\*[A-Za-zÀ-ú][^*\n]*\*\s/.test(visible), 'ênfase em Markdown não é renderizada — tire do lab.yaml');
  });

  test(`${id}: blocos copiáveis de start, reset e hint`, () => {
    for (const c of [`codisec lab start ${id}`, `codisec lab reset ${id}`, `codisec lab hint ${id}`]) {
      assert.ok(cmds.includes(c), `faltou o bloco copiável "${c}" (achados: ${cmds.join(' | ')})`);
    }
  });

  for (const task of lab.tasks) {
    test(`${id} / ${task.id}: bloco copiável de validate e saídas esperadas`, () => {
      const start = html.indexOf(`data-task-id="${task.id}"`);
      assert.ok(start >= 0, `bloco de validação do passo ${task.id} não encontrado`);
      const block = html.slice(start, html.indexOf('</details>', start));
      assert.deepEqual(
        copyCommands(block),
        [`codisec lab validate ${id} ${task.id}`],
        'o bloco do passo precisa de exatamente um comando de validate, com o slug e o id do passo',
      );
      const text = unescape(block);
      assert.ok(text.includes('data-kind="success"') && text.includes(`✓ ${task.validation.success_message}`),
        'faltou a saída esperada de sucesso');
      assert.ok(text.includes('data-kind="failure"') && text.includes(task.validation.error_message),
        'faltou a saída esperada de falha');
    });

    test(`${id} / ${task.id}: pistas não aparecem na página`, () => {
      const text = unescape(html);
      for (const hint of task.hints ?? []) {
        assert.ok(!text.includes(hint.slice(0, 60)), `pista vazou para o HTML: ${hint.slice(0, 60)}…`);
      }
    });
  }
}
