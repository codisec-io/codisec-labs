import { getCollection } from 'astro:content';

// Só para revisão local: CODISEC_INCLUIR_NAO_PUBLICADOS=1 no build mostra
// também os labs com `publicado: false`. Nenhum workflow define essa
// variável; sem ela (o padrão), esses labs ficam de fora — ver
// scripts/test-publicado.mjs.
const incluirNaoPublicados = process.env.CODISEC_INCLUIR_NAO_PUBLICADOS === '1';

// Labs visíveis no site: os com `publicado: false` no lab.yaml ficam de
// fora de todas as páginas (mesma regra do build-catalog.mjs, que os
// tira do catalog.json e dos labs/<id>.json).
export function getPublishedLabs() {
  return getCollection('labs', ({ data }) => incluirNaoPublicados || data.publicado !== false);
}
