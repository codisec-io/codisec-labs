import { defineCollection, z } from 'astro:content';
import { glob } from 'astro/loaders';

const blog = defineCollection({
  loader: glob({ pattern: '**/*.md', base: './src/content/blog' }),
  schema: z.object({
    title: z.string(),
    // Só ordena os artigos; não aparece no site nem no RSS.
    date: z.coerce.date(),
    tags: z.array(z.string()).default([]),
    excerpt: z.string(),
    author: z.string(),
    ogImage: z.string().optional(),
  }),
});

// labs/ vive na raiz do repositório (fora de site/), não em src/content/,
// porque é a fonte de verdade compartilhada com scripts/build_catalog.py
// e com a CLI — não duplicar os lab.yaml para dentro do site.
const labCheck = z.object({
  description: z.string().optional(),
  command: z.string(),
  expected_exit_code: z.number().optional(),
  expected_output: z.string().optional(),
  expected_output_contains: z.string().optional(),
  missing: z.string().optional(),
});

const labTask = z.object({
  id: z.string(),
  title: z.string(),
  objective: z.string().optional(),
  theory: z.string(),
  steps: z.array(z.string()),
  break_again_command: z.string().optional(),
  // Pistas: só a CLI mostra (codisec lab hint). A página do lab NÃO as
  // renderiza — ver src/pages/labs/[id].astro.
  hints: z.array(z.string()).optional(),
  validation: z.object({
    checks: z.array(labCheck).optional(),
    command: z.string().optional(),
    expected_exit_code: z.number().optional(),
    expected_output: z.string().optional(),
    expected_output_contains: z.string().optional(),
    success_message: z.string(),
    error_message: z.string(),
  }),
});

const labs = defineCollection({
  loader: glob({ pattern: '*/lab.yaml', base: '../labs' }),
  schema: z.object({
    id: z.string(),
    title: z.string(),
    category: z.enum(['appsec', 'devsecops', 'devops']),
    difficulty: z.enum(['beginner', 'intermediate', 'advanced']),
    duration: z.string(),
    description: z.string(),
    story: z.string().optional(),
    image: z.string(),
    hostname: z.string().optional(),
    publicado: z.boolean().default(true),
    requires_privileged: z.boolean().default(false),
    required_capabilities: z.array(z.string()).default([]),
    tags: z.array(z.string()).default([]),
    maintainers: z.array(z.string()).default([]),
    exposed_ports: z.array(z.number()).default([]),
    tasks: z.array(labTask).min(1),
    recovery: z.object({
      reset_command: z.string(),
    }),
  }),
});

export const collections = { blog, labs };
