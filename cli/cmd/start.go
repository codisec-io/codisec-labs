package cmd

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/codisec-io/codisec-labs/cli/internal/catalog"
	"github.com/codisec-io/codisec-labs/cli/internal/dockerrun"
	"github.com/codisec-io/codisec-labs/cli/internal/inlab"
	"github.com/codisec-io/codisec-labs/cli/internal/labspec"
	"github.com/codisec-io/codisec-labs/cli/internal/labstate"
)

func newStartCmd() *cobra.Command {
	var assumeYes bool

	cmd := &cobra.Command{
		Use:               "start <id>",
		Short:             "Sobe o lab localmente e abre um terminal conectado a ele",
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: completeLab,
		RunE: func(cmd *cobra.Command, args []string) error {
			if inlab.Active() {
				return errDentroDoLab("start", args[0])
			}
			ctx := cmd.Context()
			id := args[0]

			lab, err := catalog.NewClient().FetchLab(ctx, id)
			if err != nil {
				return err
			}
			if !lab.ImagePublished {
				fmt.Printf(
					"⚠️  A imagem Docker deste lab (%s) ainda não foi publicada pela equipe — não é possível iniciar agora.\n",
					lab.Image,
				)
				return nil
			}

			runner, err := dockerrun.NewRunner()
			if err != nil {
				return err
			}
			defer runner.Close()

			// Confirmação só faz sentido se o container ainda vai ser
			// criado — reconectar a um lab já rodando não muda nada.
			running, err := runner.IsRunning(ctx, lab.ID)
			if err != nil {
				return err
			}
			if !running {
				ok, err := confirmLabPermissions(cmd, *lab, assumeYes)
				if err != nil || !ok {
					return err
				}
			}

			stateDir, err := labstate.Write(*lab)
			if err != nil {
				return err
			}
			if err := runner.StartContainer(ctx, *lab, stateDir); err != nil {
				return err
			}

			fmt.Println("Conectando terminal... (Ctrl+D ou `exit` para sair — o container continua rodando)")
			fmt.Printf("Para validar uma tarefa, rode `codisec lab validate %s <tarefa>` aqui dentro ou em outro terminal.\n", lab.ID)
			return runner.AttachInteractiveShell(ctx, lab.ID)
		},
	}

	cmd.Flags().BoolVarP(&assumeYes, "yes", "y", false,
		"pula a confirmação interativa de labs que exigem modo privilegiado ou capabilities extras (uso não-interativo/scripts)")

	return cmd
}

// confirmLabPermissions pede confirmação antes de criar o container de
// um lab com requires_privileged ou required_capabilities. Retorna
// false (sem erro) se o usuário recusar. requires_privileged e
// required_capabilities não são cumulativos pra fins de aviso:
// privilégio total já cobre qualquer capability específica, então só
// um dos dois avisos é mostrado.
func confirmLabPermissions(cmd *cobra.Command, lab labspec.Lab, assumeYes bool) (bool, error) {
	out := cmd.OutOrStdout()
	var confirm func() (bool, error)
	switch {
	case lab.RequiresPrivileged:
		if assumeYes {
			fmt.Fprintln(out, "⚠️  Lab privilegiado — confirmação pulada por --yes.")
			return true, nil
		}
		confirm = func() (bool, error) { return confirmPrivileged(cmd.InOrStdin(), out) }
	case len(lab.RequiredCapabilities) > 0:
		if assumeYes {
			fmt.Fprintln(out, "ℹ️  Lab com capabilities extras — confirmação pulada por --yes.")
			return true, nil
		}
		confirm = func() (bool, error) { return confirmCapabilities(lab.RequiredCapabilities, cmd.InOrStdin(), out) }
	default:
		return true, nil
	}
	ok, err := confirm()
	if err != nil {
		return false, err
	}
	if !ok {
		fmt.Fprintln(out, "Cancelado — nenhum container foi criado.")
	}
	return ok, nil
}

// confirmPrivileged mostra o aviso de acesso privilegiado e pede
// confirmação explícita antes de subir um lab com requires_privileged:
// true — nunca em silêncio.
func confirmPrivileged(in io.Reader, out io.Writer) (bool, error) {
	fmt.Fprintln(out, "⚠️  Este lab exige acesso privilegiado ao Docker do host — equivalente")
	fmt.Fprintln(out, "    a acesso root nesta máquina. Só continue se confiar na origem")
	fmt.Fprintln(out, "    deste lab.")
	fmt.Fprintln(out)
	return readYesNo(in, out)
}

// confirmCapabilities mostra o aviso de capabilities específicas
// (required_capabilities) e pede confirmação. Deliberadamente mais
// brando que confirmPrivileged — não é acesso root, é uma permissão
// pontual (ex: NET_ADMIN pra manipular interfaces de rede).
func confirmCapabilities(caps []string, in io.Reader, out io.Writer) (bool, error) {
	fmt.Fprintf(out, "ℹ️  Este lab pede a(s) permissão(ões) de rede: %s.\n", strings.Join(caps, ", "))
	fmt.Fprintln(out, "    Isso é mais restrito que acesso root, mas ainda maior que o")
	fmt.Fprintln(out, "    padrão de um container comum.")
	fmt.Fprintln(out)
	return readYesNo(in, out)
}

// readYesNo lê uma resposta de in — só "y"/"yes" (sem diferenciar
// maiúscula/minúscula) conta como confirmação; qualquer outra coisa,
// incluindo Enter vazio ou EOF, é tratada como "não". O padrão é sempre
// negar, nunca subir um lab privilegiado (ou com capabilities extras)
// sem confirmação explícita.
func readYesNo(in io.Reader, out io.Writer) (bool, error) {
	fmt.Fprint(out, "Continuar? [y/N] ")

	line, err := bufio.NewReader(in).ReadString('\n')
	if err != nil && err != io.EOF {
		return false, fmt.Errorf("lendo confirmação: %w", err)
	}
	answer := strings.ToLower(strings.TrimSpace(line))
	return answer == "y" || answer == "yes", nil
}
