package cmd

import (
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/codisec-io/codisec-labs/cli/internal/catalog"
	"github.com/codisec-io/codisec-labs/cli/internal/dockerrun"
	"github.com/codisec-io/codisec-labs/cli/internal/inlab"
	"github.com/codisec-io/codisec-labs/cli/internal/labspec"
	"github.com/codisec-io/codisec-labs/cli/internal/labstate"
	"github.com/codisec-io/codisec-labs/cli/internal/progress"
	"github.com/codisec-io/codisec-labs/cli/internal/validator"
)

// errValidationFailed sai com código 1 sem repetir mensagem: o
// relatório do validator já disse o que falhou.
var errValidationFailed = errors.New("")

func newValidateCmd() *cobra.Command {
	return &cobra.Command{
		Use:               "validate <id> <task-id>",
		Short:             "Roda a validação de uma task e diz o que passou e o que falta (funciona dentro do lab e na sua máquina)",
		Args:              cobra.ExactArgs(2),
		ValidArgsFunction: completeLabAndTask,
		RunE: func(cmd *cobra.Command, args []string) error {
			id, taskID := args[0], args[1]
			out := cmd.OutOrStdout()

			if inlab.Active() {
				// Dentro do container: roda as checagens direto no
				// sistema, lendo o lab.json montado pela CLI do host.
				checks, err := inlab.Load(id)
				if err != nil {
					return err
				}
				task, err := findCheckTask(checks, taskID)
				if err != nil {
					return err
				}
				ok, err := validator.Run(task, inlab.Run, out)
				if ok {
					_, _, _ = inlab.Run(progress.MarkCommand(task.ID))
				}
				return validationResult(ok, err)
			}

			ctx := cmd.Context()
			lab, err := catalog.NewClient().FetchLab(ctx, id)
			if err != nil {
				return err
			}
			// Mantém o lab.json montado no container em dia com o catálogo.
			if _, err := labstate.Write(*lab); err != nil {
				return err
			}
			checks := lab.Checks()
			task, err := findCheckTask(&checks, taskID)
			if err != nil {
				return err
			}

			runner, err := dockerrun.NewRunner()
			if err != nil {
				return err
			}
			defer runner.Close()

			ok, err := validator.Run(task, func(command string) (int, string, error) {
				r, err := runner.RunCommand(ctx, lab.ID, command)
				return r.ExitCode, r.Output, err
			}, out)
			if ok {
				_, _ = runner.RunCommand(ctx, lab.ID, progress.MarkCommand(task.ID))
			}
			return validationResult(ok, err)
		},
	}
}

func validationResult(ok bool, err error) error {
	if err != nil {
		return err
	}
	if !ok {
		return errValidationFailed
	}
	return nil
}

func findCheckTask(c *labspec.Checks, taskID string) (labspec.CheckTask, error) {
	task, ok := c.FindTask(taskID)
	if !ok {
		return task, fmt.Errorf("task %q não existe no lab %q (tasks: %s)", taskID, c.ID, strings.Join(c.TaskIDs(), ", "))
	}
	return task, nil
}
