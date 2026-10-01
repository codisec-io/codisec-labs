// Converte o subconjunto mínimo de Markdown usado em labs/*/lab.yaml
// (crases para código inline) em HTML seguro. Não é um parser de
// Markdown completo de propósito — os steps são texto curto de uma
// linha, nunca precisaram de mais que isso.
function escapeHtml(text: string): string {
  return text
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;');
}

export function renderInlineMarkdown(text: string): string {
  const parts = text.split(/(`[^`]+`)/g);
  return parts
    .map((part) =>
      part.startsWith('`') && part.endsWith('`')
        ? `<code>${escapeHtml(part.slice(1, -1))}</code>`
        : escapeHtml(part)
    )
    .join('');
}

// Texto de vários parágrafos (história do caso, objetivo, conceito):
// parágrafos separados por linha em branco e blocos de código cercados
// por ``` (indentação preservada — YAML depende dela). Fora dos blocos,
// só o Markdown inline de renderInlineMarkdown.
export function renderBlockMarkdown(text: string): string {
  const out: string[] = [];
  const blocks = text.replace(/\r\n/g, '\n').split(/^```[a-z]*\n([\s\S]*?)^```\s*$/m);
  blocks.forEach((block, i) => {
    if (i % 2 === 1) {
      out.push(`<pre class="lab-code"><code>${escapeHtml(block.replace(/\n$/, ''))}</code></pre>`);
      return;
    }
    for (const para of block.split(/\n\s*\n/)) {
      const t = para.trim();
      if (t) out.push(`<p>${renderInlineMarkdown(t.replace(/\s*\n\s*/g, ' '))}</p>`);
    }
  });
  return out.join('\n');
}
