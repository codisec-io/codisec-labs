import { getCollection } from 'astro:content';

// Labs visíveis no site: os com `publicado: false` no lab.yaml ficam de
// fora de todas as páginas (mesma regra do build-catalog.mjs, que os
// tira do catalog.json e dos labs/<id>.json).
export function getPublishedLabs() {
  return getCollection('labs', ({ data }) => data.publicado !== false);
}
