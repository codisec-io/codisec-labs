// Gera, a partir do lab.yaml, a saída que `codisec lab validate` imprime
// — mesmo formato de cli/internal/validator/validator.go. Se mudar lá,
// mudar aqui (o teste do site confere os blocos gerados).

interface Check {
  description?: string;
  command?: string;
  expected_output?: string;
  missing?: string;
}

interface Validation {
  checks?: Check[];
  command?: string;
  expected_output?: string;
  success_message: string;
  error_message: string;
}

interface Task {
  id: string;
  title: string;
  validation: Validation;
}

function allChecks(v: Validation): Check[] {
  if (v.checks && v.checks.length > 0) return v.checks;
  return [{ command: v.command, expected_output: v.expected_output }];
}

function label(c: Check, i: number, total: number): string {
  return c.description || `checagem ${i + 1} de ${total}`;
}

export function successOutput(task: Task): string {
  const checks = allChecks(task.validation);
  return [
    `Validando: ${task.title}`,
    ...checks.map((c, i) => `  [ok]      ${label(c, i, checks.length)}`),
    `✓ ${task.validation.success_message}`,
  ].join('\n');
}

// Exemplo de falha com todas as checagens falhando (o estado inicial
// do passo). Valores obtidos de verdade só aparecem no terminal.
export function failureOutput(task: Task): string {
  const checks = allChecks(task.validation);
  const lines = [`Validando: ${task.title}`];
  checks.forEach((c, i) => {
    lines.push(`  [falhou]  ${label(c, i, checks.length)}`);
    let detail = c.missing ?? '';
    if (c.expected_output) {
      const expected = `(obtido: …, esperado: ${c.expected_output})`;
      detail = detail ? `${detail} ${expected}` : expected;
    }
    if (detail) lines.push(`            falta: ${detail}`);
  });
  const n = checks.length;
  const verb = n > 1 ? 'checagens falharam' : 'checagens falhou';
  lines.push(`✗ ${n} de ${n} ${verb}. ${task.validation.error_message}`);
  return lines.join('\n');
}

export const startCommand = (labId: string) => `codisec lab start ${labId}`;
export const resetCommand = (labId: string) => `codisec lab reset ${labId}`;
export const hintCommand = (labId: string) => `codisec lab hint ${labId}`;
export const validateCommand = (labId: string, taskId: string) => `codisec lab validate ${labId} ${taskId}`;
