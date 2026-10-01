// Package labspec define as estruturas Go que espelham o formato gerado
// por scripts/build_catalog.py (catalog.json e labs/<id>.json), que por
// sua vez espelha labs/schema.json. Se um desses três mudar, os outros
// dois precisam mudar junto.
package labspec

import "strings"

// CatalogEntry é uma entrada do índice em /catalog.json — leve, sem as
// tasks completas (essas só existem no /labs/<id>.json de cada lab).
type CatalogEntry struct {
	ID                   string   `json:"id"`
	Title                string   `json:"title"`
	Category             string   `json:"category"`
	Difficulty           string   `json:"difficulty"`
	Duration             string   `json:"duration"`
	Description          string   `json:"description"`
	Tags                 []string `json:"tags"`
	Image                string   `json:"image"`
	ImagePublished       bool     `json:"image_published"`
	RequiresPrivileged   bool     `json:"requires_privileged"`
	RequiredCapabilities []string `json:"required_capabilities"`
	TaskCount            int      `json:"task_count"`
	Maintainers          []string `json:"maintainers"`
}

// Catalog é o conteúdo de /catalog.json.
type Catalog struct {
	SchemaVersion int            `json:"schema_version"`
	GeneratedAt   string         `json:"generated_at"`
	Total         int            `json:"total"`
	Labs          []CatalogEntry `json:"labs"`
}

// Validation é o bloco validation de uma task.
type Validation struct {
	Command                string `json:"command"`
	ExpectedExitCode       *int   `json:"expected_exit_code,omitempty"`
	ExpectedOutputContains string `json:"expected_output_contains,omitempty"`
	SuccessMessage         string `json:"success_message"`
	ErrorMessage           string `json:"error_message"`
}

// Passed diz se o resultado de validation.command satisfaz a
// validação. Mesma regra no host (docker exec) e dentro do container
// (codisec lab validate rodando lá) — por isso mora aqui, não em cmd/.
func (v Validation) Passed(exitCode int, output string) bool {
	if v.ExpectedExitCode != nil {
		if exitCode != *v.ExpectedExitCode {
			return false
		}
	} else if v.ExpectedOutputContains == "" {
		// Nem exit code nem saída esperada foram declarados no
		// lab.yaml — cai pro padrão mais comum: sucesso é sair com 0.
		if exitCode != 0 {
			return false
		}
	}
	if v.ExpectedOutputContains != "" && !strings.Contains(output, v.ExpectedOutputContains) {
		return false
	}
	return true
}

// Task é uma tarefa dentro de um lab (theory → steps → validation).
type Task struct {
	ID                string     `json:"id"`
	Title             string     `json:"title"`
	Theory            string     `json:"theory"`
	Steps             []string   `json:"steps"`
	BreakAgainCommand string     `json:"break_again_command,omitempty"`
	Validation        Validation `json:"validation"`
}

// Recovery é o bloco recovery de um lab.
type Recovery struct {
	ResetCommand string `json:"reset_command"`
}

// Lab é o conteúdo completo de /labs/<id>.json — equivalente ao
// lab.yaml original, mas em JSON, sem precisar de parser YAML na CLI.
type Lab struct {
	ID                   string   `json:"id"`
	Title                string   `json:"title"`
	Category             string   `json:"category"`
	Difficulty           string   `json:"difficulty"`
	Duration             string   `json:"duration"`
	Description          string   `json:"description"`
	Image                string   `json:"image"`
	Hostname             string   `json:"hostname,omitempty"`
	ImagePublished       bool     `json:"image_published"`
	RequiresPrivileged   bool     `json:"requires_privileged"`
	RequiredCapabilities []string `json:"required_capabilities"`
	Tags                 []string `json:"tags"`
	Maintainers          []string `json:"maintainers"`
	ExposedPorts         []int    `json:"exposed_ports"`
	Tasks                []Task   `json:"tasks"`
	Recovery             Recovery `json:"recovery"`
}

// FindTask procura uma task pelo id dentro do lab.
func (l Lab) FindTask(taskID string) (Task, bool) {
	for _, t := range l.Tasks {
		if t.ID == taskID {
			return t, true
		}
	}
	return Task{}, false
}

// CheckTask e Checks são o subconjunto do lab que vai pra DENTRO do
// container (/etc/codisec/lab.json, montado só-leitura pela CLI do
// host): só o necessário pro `codisec lab validate/reset` rodar lá
// dentro. Teoria, passos e pistas ficam de fora de propósito — pista é
// servida só pela CLI do host.
type CheckTask struct {
	ID         string     `json:"id"`
	Title      string     `json:"title"`
	Validation Validation `json:"validation"`
}

type Checks struct {
	ID       string      `json:"id"`
	Tasks    []CheckTask `json:"tasks"`
	Recovery Recovery    `json:"recovery"`
}

// Checks extrai do lab completo só o que o container precisa.
func (l Lab) Checks() Checks {
	c := Checks{ID: l.ID, Recovery: l.Recovery}
	for _, t := range l.Tasks {
		c.Tasks = append(c.Tasks, CheckTask{ID: t.ID, Title: t.Title, Validation: t.Validation})
	}
	return c
}

// FindTask procura uma task pelo id nas checagens.
func (c Checks) FindTask(taskID string) (CheckTask, bool) {
	for _, t := range c.Tasks {
		if t.ID == taskID {
			return t, true
		}
	}
	return CheckTask{}, false
}

// TaskIDs lista os ids das tasks, na ordem — usado em mensagens de erro.
func (c Checks) TaskIDs() []string {
	ids := make([]string, 0, len(c.Tasks))
	for _, t := range c.Tasks {
		ids = append(ids, t.ID)
	}
	return ids
}

// ContainerHostname é o hostname do container do lab: o campo
// hostname do lab.yaml, ou, se ausente, o derivado do id (ver
// Hostname). Aparece no prompt (root@lab-ansible:/app#) e em prints de
// suporte — bem mais legível que o hash do container.
func (l Lab) ContainerHostname() string {
	if l.Hostname != "" {
		return l.Hostname
	}
	return Hostname(l.ID)
}

// Hostname deriva um hostname do id: "lab-" + o primeiro trecho do id
// depois da categoria (devops-ansible-fundamentos → lab-ansible).
func Hostname(labID string) string {
	short := labID
	for _, prefix := range []string{"devsecops-", "devops-", "appsec-"} {
		if strings.HasPrefix(short, prefix) {
			short = strings.TrimPrefix(short, prefix)
			break
		}
	}
	if i := strings.Index(short, "-"); i > 0 {
		short = short[:i]
	}
	return "lab-" + short
}

// ContainerName é o nome fixo do container Docker de um lab — permite
// localizar o container em start/validate/stop/reset sem guardar estado
// próprio em disco. Função de pacote (não método) porque comandos como
// `codisec lab stop <id>` operam só com o id, sem precisar buscar o
// lab completo na rede.
func ContainerName(labID string) string {
	return "codisec-lab-" + labID
}
