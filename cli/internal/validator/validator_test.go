package validator

import (
	"strings"
	"testing"

	"github.com/codisec-io/codisec-labs/cli/internal/labspec"
)

func fakeExec(results map[string]struct {
	code int
	out  string
}) Exec {
	return func(cmd string) (int, string, error) {
		r := results[cmd]
		return r.code, r.out, nil
	}
}

func TestRunRelatorioComFalha(t *testing.T) {
	task := labspec.CheckTask{
		Title: "3. Correção",
		Validation: labspec.Validation{
			Checks: []labspec.Check{
				{Description: "API respondendo", Command: "a"},
				{Description: "perfil de outro usuário bloqueado", Command: "b", ExpectedOutput: "403", Missing: "a API ainda devolve dados de outro usuário"},
			},
			SuccessMessage: "Corrigido!",
			ErrorMessage:   "Revise a checagem de autorização.",
		},
	}
	var sb strings.Builder
	ok, err := Run(task, fakeExec(map[string]struct {
		code int
		out  string
	}{"a": {0, ""}, "b": {0, "200"}}), &sb)
	if err != nil || ok {
		t.Fatalf("Run = %v, %v; queria false, nil", ok, err)
	}
	want := "Validando: 3. Correção\n" +
		"  [ok]      API respondendo\n" +
		"  [falhou]  perfil de outro usuário bloqueado\n" +
		"            falta: a API ainda devolve dados de outro usuário (obtido: 200, esperado: 403)\n" +
		"✗ 1 de 2 checagens falhou. Revise a checagem de autorização.\n"
	if sb.String() != want {
		t.Errorf("saída:\n%s\nqueria:\n%s", sb.String(), want)
	}
}

func TestRunTudoOk(t *testing.T) {
	task := labspec.CheckTask{Title: "1. X", Validation: labspec.Validation{Command: "a", SuccessMessage: "Feito."}}
	var sb strings.Builder
	ok, _ := Run(task, fakeExec(nil), &sb)
	if !ok || !strings.HasSuffix(sb.String(), "✓ Feito.\n") {
		t.Errorf("ok=%v saída=%q", ok, sb.String())
	}
}

// JSON publicado: command de topo e error_message são o aviso para CLIs
// antigas; a CLI atual ignora o command (há checks) e usa failure_message.
func TestRunIgnoraCompatibilidadeLegada(t *testing.T) {
	task := labspec.CheckTask{
		Title: "1. X",
		Validation: labspec.Validation{
			Checks:         []labspec.Check{{Description: "arquivo existe", Command: "check"}},
			Command:        "echo 'atualize' >&2; exit 1",
			ErrorMessage:   "Sua CLI codisec está desatualizada…",
			FailureMessage: "O arquivo ainda não existe.",
			SuccessMessage: "Feito.",
		},
	}
	var ran []string
	exec := func(cmd string) (int, string, error) {
		ran = append(ran, cmd)
		return 1, "", nil
	}
	var sb strings.Builder
	if ok, _ := Run(task, exec, &sb); ok {
		t.Fatal("deveria falhar")
	}
	if len(ran) != 1 || ran[0] != "check" {
		t.Errorf("rodou %q; queria só a checagem, nunca o command legado", ran)
	}
	if !strings.HasSuffix(sb.String(), "✗ 1 de 1 checagens falhou. O arquivo ainda não existe.\n") {
		t.Errorf("saída = %q", sb.String())
	}
}
