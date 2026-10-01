// Compatibilidade com CLIs antigas (≤ v0.1.1) no JSON publicado de cada lab.
//
// A CLI antiga só entende uma checagem por passo (validation.command) e,
// quando ela falha, imprime apenas "✗ " + validation.error_message — a
// saída do comando é descartada. Um passo no formato novo
// (validation.checks) sem command seria rodado como `sh -c ""`, que sai
// com 0: a CLI antiga APROVARIA tudo.
//
// Por isso, para passos com checks, o JSON publicado leva:
//   command          → imprime o aviso de atualização e sai com 1;
//   error_message    → o mesmo aviso (é o único texto que a CLI antiga mostra);
//   failure_message  → a mensagem real do passo, lida pela CLI nova.
// A CLI nova ignora command quando há checks e prefere failure_message.
// O lab.yaml não muda.

export const INSTALL_URL = 'https://labs.codisec.com.br/install.sh';
export const UPDATE_NOTICE =
  'Sua CLI codisec está desatualizada e não sabe validar este passo. ' +
  `Atualize com: curl -sSL ${INSTALL_URL} | bash ` +
  '(no Windows, veja https://labs.codisec.com.br/#instalar) e rode o comando de novo.';

// echo com aspas simples: o aviso não pode conter aspas simples.
if (UPDATE_NOTICE.includes("'")) throw new Error('UPDATE_NOTICE não pode ter aspas simples');
export const LEGACY_COMMAND = `echo '${UPDATE_NOTICE}' >&2; exit 1`;

export function withLegacyCompat(lab) {
  return {
    ...lab,
    tasks: lab.tasks.map((task) => {
      const v = task.validation;
      if (!v.checks || v.checks.length === 0) return task;
      return {
        ...task,
        validation: {
          ...v,
          command: LEGACY_COMMAND,
          error_message: UPDATE_NOTICE,
          failure_message: v.error_message,
        },
      };
    }),
  };
}
