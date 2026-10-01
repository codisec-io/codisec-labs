package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/codisec-io/codisec-labs/cli/internal/catalog"
	"github.com/codisec-io/codisec-labs/cli/internal/dockerrun"
	"github.com/codisec-io/codisec-labs/cli/internal/inlab"
	"github.com/codisec-io/codisec-labs/cli/internal/labstate"
	"github.com/codisec-io/codisec-labs/cli/internal/progress"
)

func newResetCmd() *cobra.Command {
	var assumeYes bool

	cmd := &cobra.Command{
		Use:   "reset <id>",
		Short: "Volta o lab ao estado inicial (na sua máquina: recria o container; dentro do lab: refaz o setup inicial)",
		Long: "Na sua máquina, `codisec lab reset <id>` apaga o container do lab e cria um novo,\n" +
			"do zero — tudo que foi feito dentro dele se perde.\n\n" +
			"Dentro do terminal do lab, `codisec lab reset <id>` refaz só o setup do estado\n" +
			"inicial (restaura os arquivos e serviços do exercício), sem recriar o container —\n" +
			"um container não consegue recriar a si mesmo.",
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: completeLab,
		RunE: func(cmd *cobra.Command, args []string) error {
			id := args[0]

			if inlab.Active() {
				checks, err := inlab.Load(id)
				if err != nil {
					return err
				}
				code, output, err := inlab.Run("{ " + checks.Recovery.ResetCommand + "\n} && " + progress.ClearCommand)
				if err != nil {
					return err
				}
				if code != 0 {
					return fmt.Errorf("reset terminou com código %d:\n%s", code, output)
				}
				fmt.Println("✓ Setup do estado inicial refeito dentro do container.")
				fmt.Printf("  Para recriar o container do zero, rode no terminal da sua máquina: codisec lab reset %s\n", id)
				return nil
			}

			ctx := cmd.Context()
			lab, err := catalog.NewClient().FetchLab(ctx, id)
			if err != nil {
				return err
			}

			ok, err := confirmLabPermissions(cmd, *lab, assumeYes)
			if err != nil || !ok {
				return err
			}

			runner, err := dockerrun.NewRunner()
			if err != nil {
				return err
			}
			defer runner.Close()

			if err := runner.StopAndRemove(ctx, lab.ID); err != nil {
				return err
			}
			stateDir, err := labstate.Write(*lab)
			if err != nil {
				return err
			}
			if err := runner.StartContainer(ctx, *lab, stateDir); err != nil {
				return err
			}

			fmt.Println("✓ Lab recriado do zero, no estado inicial.")
			fmt.Printf("  Abra o terminal dele com: codisec lab start %s\n", lab.ID)
			return nil
		},
	}

	cmd.Flags().BoolVarP(&assumeYes, "yes", "y", false,
		"pula a confirmação de labs que exigem modo privilegiado ou capabilities extras")

	return cmd
}
