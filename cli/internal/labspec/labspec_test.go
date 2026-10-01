package labspec

import (
	"encoding/json"
	"strings"
	"testing"
)

type execResult struct {
	ExitCode int
	Output   string
}

func intPtr(i int) *int { return &i }

// Espelha os três padrões reais usados em labs/*/lab.yaml (ver
// appsec-idor-api): só exit code, só output, e o caso sem nenhum dos
// dois declarado.
func TestValidationPassed(t *testing.T) {
	cases := []struct {
		name   string
		v      Validation
		result execResult
		want   bool
	}{
		{
			name:   "exit code esperado bate (grep -q)",
			v:      Validation{ExpectedExitCode: intPtr(0)},
			result: execResult{ExitCode: 0},
			want:   true,
		},
		{
			name:   "exit code esperado não bate",
			v:      Validation{ExpectedExitCode: intPtr(0)},
			result: execResult{ExitCode: 1},
			want:   false,
		},
		{
			name:   "só output esperado, sem checar exit code (curl -w %{http_code})",
			v:      Validation{ExpectedOutputContains: "403"},
			result: execResult{ExitCode: 0, Output: "403"},
			want:   true,
		},
		{
			name:   "output esperado ausente na saída",
			v:      Validation{ExpectedOutputContains: "403"},
			result: execResult{ExitCode: 0, Output: "200"},
			want:   false,
		},
		{
			name:   "nem exit code nem output declarados — padrão é exit 0",
			v:      Validation{},
			result: execResult{ExitCode: 0},
			want:   true,
		},
		{
			name:   "nem exit code nem output declarados, comando falhou",
			v:      Validation{},
			result: execResult{ExitCode: 1},
			want:   false,
		},
		{
			name:   "exit code E output declarados, os dois batem",
			v:      Validation{ExpectedExitCode: intPtr(0), ExpectedOutputContains: "ok"},
			result: execResult{ExitCode: 0, Output: "ok"},
			want:   true,
		},
		{
			name:   "exit code bate mas output não",
			v:      Validation{ExpectedExitCode: intPtr(0), ExpectedOutputContains: "ok"},
			result: execResult{ExitCode: 0, Output: "nope"},
			want:   false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.v.AllChecks()[0].Passed(tc.result.ExitCode, tc.result.Output)
			if got != tc.want {
				t.Errorf("Passed(%+v, %+v) = %v, queria %v", tc.v, tc.result, got, tc.want)
			}
		})
	}
}

func TestHostname(t *testing.T) {
	cases := map[string]string{
		"devops-ansible-fundamentos":     "lab-ansible",
		"devops-docker-fundamentos":      "lab-docker",
		"appsec-idor-api":                "lab-idor",
		"devsecops-container-scan-trivy": "lab-container", // derivado; o lab.yaml sobrescreve com lab-trivy
		"semcategoria":                   "lab-semcategoria",
	}
	for id, want := range cases {
		if got := Hostname(id); got != want {
			t.Errorf("Hostname(%q) = %q, queria %q", id, got, want)
		}
	}
}

// O lab.json que vai pra dentro do container não pode carregar teoria
// nem passos (nem, no futuro, pistas) — só o necessário pra validar.
func TestChecksOmiteConteudoDidatico(t *testing.T) {
	lab := Lab{
		ID:       "x",
		Tasks:    []Task{{ID: "t1", Title: "T", Theory: "TEORIA-SECRETA", Steps: []string{"PASSO-SECRETO"}, Hints: []string{"PISTA-SECRETA"}, Validation: Validation{Command: "true"}}},
		Recovery: Recovery{ResetCommand: "true"},
	}
	data, err := json.Marshal(lab.Checks())
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"TEORIA-SECRETA", "PASSO-SECRETO", "PISTA-SECRETA"} {
		if strings.Contains(string(data), s) {
			t.Errorf("Checks() vazou %q: %s", s, data)
		}
	}
	if _, ok := lab.Checks().FindTask("t1"); !ok {
		t.Error("Checks() perdeu a task t1")
	}
}

func TestContainerHostnameUsaCampoDoYaml(t *testing.T) {
	if got := (Lab{ID: "devsecops-container-scan-trivy", Hostname: "lab-trivy"}).ContainerHostname(); got != "lab-trivy" {
		t.Errorf("com hostname no yaml = %q, queria lab-trivy", got)
	}
	if got := (Lab{ID: "devops-ansible-fundamentos"}).ContainerHostname(); got != "lab-ansible" {
		t.Errorf("sem hostname no yaml = %q, queria lab-ansible", got)
	}
}

// Regressão do bug "0" dentro de "10": com 10 chaves AKIA no arquivo,
// `grep -c AKIA` imprime "10" e a validação antiga (expected_output_contains:
// "0") passava. expected_output compara a saída inteira.
func TestExpectedOutputExatoNaoCasaSubstring(t *testing.T) {
	c := Check{ExpectedOutput: "0"}
	cases := []struct {
		out  string
		want bool
	}{
		{"10\n", false},
		{"20", false},
		{"0\n", true},
		{"  0  ", true},
		{"", false},
	}
	for _, tc := range cases {
		if got := c.Passed(0, tc.out); got != tc.want {
			t.Errorf("ExpectedOutput \"0\" com saída %q = %v, queria %v", tc.out, got, tc.want)
		}
	}
	// expected_output sozinho não exige exit 0 (grep -c sai com 1 quando conta 0).
	if !c.Passed(1, "0\n") {
		t.Error("ExpectedOutput \"0\" com exit 1 e saída 0 deveria passar")
	}
}

func TestAllChecksFormatoAntigoEListaNova(t *testing.T) {
	old := Validation{Command: "true", ExpectedOutput: "403"}
	if cs := old.AllChecks(); len(cs) != 1 || cs[0].Command != "true" || cs[0].ExpectedOutput != "403" {
		t.Errorf("formato antigo virou %+v", cs)
	}
	nova := Validation{Checks: []Check{{Command: "a"}, {Command: "b"}}, Command: "ignorado"}
	if cs := nova.AllChecks(); len(cs) != 2 || cs[0].Command != "a" {
		t.Errorf("lista nova virou %+v", cs)
	}
}
