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
)

func newValidateCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "validate <id> <task-id>",
		Short: "Roda a validação de uma task e diz se ela passou (funciona dentro do lab e na sua máquina)",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, taskID := args[0], args[1]

			var (
				checks   *labspec.Checks
				exitCode int
				output   string
			)

			if inlab.Active() {
				// Dentro do container: roda a checagem direto no sistema,
				// lendo o lab.json montado pela CLI do host.
				c, err := inlab.Load(id)
				if err != nil {
					return err
				}
				checks = c
				task, err := findCheckTask(checks, taskID)
				if err != nil {
					return err
				}
				exitCode, output, err = inlab.Run(task.Validation.Command)
				if err != nil {
					return err
				}
			} else {
				ctx := cmd.Context()
				lab, err := catalog.NewClient().FetchLab(ctx, id)
				if err != nil {
					return err
				}
				// Mantém o lab.json montado no container em dia com o catálogo.
				if _, err := labstate.Write(*lab); err != nil {
					return err
				}
				c := lab.Checks()
				checks = &c
				task, err := findCheckTask(checks, taskID)
				if err != nil {
					return err
				}

				runner, err := dockerrun.NewRunner()
				if err != nil {
					return err
				}
				defer runner.Close()

				result, err := runner.RunCommand(ctx, lab.ID, task.Validation.Command)
				if err != nil {
					return err
				}
				exitCode, output = result.ExitCode, result.Output
			}

			task, _ := checks.FindTask(taskID)
			if task.Validation.Passed(exitCode, output) {
				fmt.Println("✓ " + task.Validation.SuccessMessage)
				return nil
			}
			fmt.Println("✗ " + task.Validation.ErrorMessage)
			return errors.New("validação falhou")
		},
	}
}

func findCheckTask(c *labspec.Checks, taskID string) (labspec.CheckTask, error) {
	task, ok := c.FindTask(taskID)
	if !ok {
		return task, fmt.Errorf("task %q não existe no lab %q (tasks: %s)", taskID, c.ID, strings.Join(c.TaskIDs(), ", "))
	}
	return task, nil
}
