package cmd

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/codisec-io/codisec-labs/cli/internal/catalog"
	"github.com/codisec-io/codisec-labs/cli/internal/dockerrun"
	"github.com/codisec-io/codisec-labs/cli/internal/inlab"
	"github.com/codisec-io/codisec-labs/cli/internal/labspec"
	"github.com/codisec-io/codisec-labs/cli/internal/progress"
)

func newHintCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "hint <id> [task-id]",
		Short: "Mostra a próxima pista de um passo (uma por vez, do geral para o específico)",
		Long: "Cada chamada revela o próximo nível de pista do passo (até 3) e lembra o que já foi\n" +
			"mostrado em ~/.codisec/pistas.json. Sem task-id, usa o primeiro passo do lab que\n" +
			"ainda não foi validado. Roda no terminal da sua máquina, não dentro do lab.",
		Args:              cobra.RangeArgs(1, 2),
		ValidArgsFunction: completeLabAndTask,
		RunE: func(cmd *cobra.Command, args []string) error {
			if inlab.Active() {
				return errDentroDoLab("hint", args...)
			}
			ctx := cmd.Context()
			out := cmd.OutOrStdout()

			lab, err := catalog.NewClient().FetchLab(ctx, args[0])
			if err != nil {
				return err
			}

			var task labspec.Task
			if len(args) == 2 {
				t, ok := findTask(lab, args[1])
				if !ok {
					checks := lab.Checks()
					_, err := findCheckTask(&checks, args[1])
					return err
				}
				task = t
			} else {
				t, note, done := nextPendingTask(cmd, lab)
				if done {
					fmt.Fprintf(out, "Todos os passos de %s já foram validados — não há pista pendente.\n", lab.ID)
					fmt.Fprintf(out, "Para rever as pistas de um passo: codisec lab hint %s <passo>\n", lab.ID)
					return nil
				}
				if note != "" {
					fmt.Fprintln(out, note)
				}
				task = t
			}

			if len(task.Hints) == 0 {
				fmt.Fprintf(out, "O passo %q ainda não tem pistas.\n", task.Title)
				return nil
			}

			st, err := progress.LoadHints()
			if err != nil {
				return err
			}
			before := st.Shown(lab.ID, task.ID)
			shown := before + 1
			if shown > len(task.Hints) {
				shown = len(task.Hints)
			}
			st.SetShown(lab.ID, task.ID, shown)
			if err := st.Save(); err != nil {
				return err
			}

			printHints(out, lab.ID, task, shown, shown > before)
			return nil
		},
	}
}

func findTask(lab *labspec.Lab, taskID string) (labspec.Task, bool) {
	for _, t := range lab.Tasks {
		if t.ID == taskID {
			return t, true
		}
	}
	return labspec.Task{}, false
}

// nextPendingTask escolhe o primeiro passo ainda não validado, lendo os
// marcadores que o validate deixa dentro do container. Se o lab não
// estiver rodando, cai no primeiro passo e avisa.
func nextPendingTask(cmd *cobra.Command, lab *labspec.Lab) (task labspec.Task, note string, allDone bool) {
	runner, err := dockerrun.NewRunner()
	if err == nil {
		defer runner.Close()
		res, err := runner.RunCommand(cmd.Context(), lab.ID, progress.ListCommand)
		if err == nil {
			done := progress.ParseValidated(res.Output)
			for _, t := range lab.Tasks {
				if !done[t.ID] {
					return t, "", false
				}
			}
			return labspec.Task{}, "", true
		}
	}
	return lab.Tasks[0], fmt.Sprintf("(o lab não está rodando — mostrando a pista do primeiro passo; para outro, rode: codisec lab hint %s <passo>)", lab.ID), false
}

func printHints(out io.Writer, labID string, task labspec.Task, shown int, revealed bool) {
	total := len(task.Hints)
	fmt.Fprintf(out, "Pistas — %s\n", task.Title)
	for i := 0; i < shown; i++ {
		label := fmt.Sprintf("Pista %d de %d", i+1, total)
		if revealed && i == shown-1 {
			label += " (nova)"
		}
		fmt.Fprintf(out, "\n  %s:\n%s\n", label, wrap(task.Hints[i], "    ", 76))
	}
	fmt.Fprintln(out)
	if shown < total {
		fmt.Fprintf(out, "Ainda travado? Rode de novo para a pista %d de %d: codisec lab hint %s %s\n", shown+1, total, labID, task.ID)
	} else {
		fmt.Fprintln(out, "Essa é a última pista deste passo.")
	}
}

// wrap quebra texto em linhas de até width colunas, com indent.
func wrap(text, indent string, width int) string {
	var b strings.Builder
	for pi, para := range strings.Split(strings.TrimSpace(text), "\n") {
		if pi > 0 {
			b.WriteString("\n")
		}
		// Linha de código (indentada ou item de lista YAML): sai literal,
		// sem reflow — a indentação faz parte do conteúdo.
		if strings.HasPrefix(para, " ") || strings.HasPrefix(para, "- ") {
			b.WriteString(indent + "  " + para)
			continue
		}
		line := indent
		for _, word := range codeAwareFields(para) {
			if len([]rune(line))+len([]rune(word)) > width && strings.TrimSpace(line) != "" {
				b.WriteString(strings.TrimRight(line, " ") + "\n")
				line = indent
			}
			line += word + " "
		}
		b.WriteString(strings.TrimRight(line, " "))
	}
	return b.String()
}

// codeAwareFields separa por espaço, mas mantém `trechos entre crases`
// inteiros — um comando quebrado no meio não dá pra copiar.
func codeAwareFields(s string) []string {
	var words []string
	var cur strings.Builder
	inCode := false
	for _, r := range s {
		switch {
		case r == '`':
			inCode = !inCode
			cur.WriteRune(r)
		case r == ' ' && !inCode:
			if cur.Len() > 0 {
				words = append(words, cur.String())
				cur.Reset()
			}
		default:
			cur.WriteRune(r)
		}
	}
	if cur.Len() > 0 {
		words = append(words, cur.String())
	}
	return words
}
