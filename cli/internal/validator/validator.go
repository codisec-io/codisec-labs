// Package validator roda as checagens de uma task e escreve o
// resultado num formato único, igual no host e dentro do container:
//
//	Validando: 3. Correção — aplique a checagem de autorização
//	  [ok]      API respondendo na porta 5000
//	  [falhou]  Perfil de outro usuário bloqueado
//	            falta: a API ainda devolve dados de outro usuário (obtido: 200, esperado: 403)
//	✗ 1 de 2 checagens falhou. <error_message do lab.yaml>
package validator

import (
	"fmt"
	"io"
	"strings"

	"github.com/codisec-io/codisec-labs/cli/internal/labspec"
)

// Exec roda um comando de checagem e devolve exit code e saída
// combinada — via docker exec (host) ou sh -c local (dentro do lab).
type Exec func(command string) (exitCode int, output string, err error)

// Run roda todas as checagens da task (mesmo depois de uma falha, pro
// aluno ver tudo que falta de uma vez), escreve o relatório em w e diz
// se todas passaram.
func Run(task labspec.CheckTask, exec Exec, w io.Writer) (bool, error) {
	fmt.Fprintf(w, "Validando: %s\n", task.Title)

	checks := task.Validation.AllChecks()
	failed := 0
	for i, c := range checks {
		code, out, err := exec(c.Command)
		if err != nil {
			return false, err
		}
		desc := c.Description
		if desc == "" {
			desc = fmt.Sprintf("checagem %d de %d", i+1, len(checks))
		}
		if c.Passed(code, out) {
			fmt.Fprintf(w, "  [ok]      %s\n", desc)
			continue
		}
		failed++
		fmt.Fprintf(w, "  [falhou]  %s\n", desc)
		if detail := missing(c, out); detail != "" {
			fmt.Fprintf(w, "            falta: %s\n", detail)
		}
	}

	if failed == 0 {
		fmt.Fprintf(w, "✓ %s\n", task.Validation.SuccessMessage)
		return true, nil
	}
	plural := "checagens falhou"
	if failed > 1 {
		plural = "checagens falharam"
	}
	fmt.Fprintf(w, "✗ %d de %d %s. %s\n", failed, len(checks), plural, task.Validation.ErrorMessage)
	return false, nil
}

// missing monta a linha "falta:" — o texto do lab.yaml e, quando a
// checagem compara a saída exata (número, código HTTP), o valor obtido.
func missing(c labspec.Check, out string) string {
	detail := c.Missing
	if c.ExpectedOutput != "" {
		got := strings.TrimSpace(out)
		if i := strings.IndexByte(got, '\n'); i >= 0 {
			got = got[:i] + " …"
		}
		if len(got) > 60 {
			got = got[:60] + "…"
		}
		if got == "" {
			got = "(nada)"
		}
		obtained := fmt.Sprintf("(obtido: %s, esperado: %s)", got, c.ExpectedOutput)
		if detail == "" {
			return obtained
		}
		return detail + " " + obtained
	}
	return detail
}
