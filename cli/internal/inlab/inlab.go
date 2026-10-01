// Package inlab é o modo "dentro do container" da CLI: o mesmo binário
// codisec é copiado para /usr/local/bin de toda imagem de lab (ver
// lab-base/Dockerfile), e lá dentro validate/reset rodam as checagens
// direto no sistema, sem Docker e sem rede — lendo o lab.json que a CLI
// do host montou só-leitura em /etc/codisec.
package inlab

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/codisec-io/codisec-labs/cli/internal/labspec"
	"github.com/codisec-io/codisec-labs/cli/internal/labstate"
)

// marker é criado por lab-base/rootfs/usr/local/lib/codisec/install-base.sh
// no build da imagem — só existe dentro de um container de lab.
const marker = "/usr/local/lib/codisec/dentro-do-lab"

// Active diz se este processo está rodando dentro de um container de lab.
func Active() bool {
	_, err := os.Stat(marker)
	return err == nil
}

// Load lê as checagens montadas pela CLI do host e confere que são do
// lab pedido.
func Load(labID string) (*labspec.Checks, error) {
	path := filepath.Join(labstate.MountTarget, labstate.FileName)
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf(
			"%s não existe neste container — ele foi criado por uma versão antiga da CLI.\n"+
				"Atualize a CLI e, no terminal da sua máquina (fora do lab), rode: codisec lab reset %s",
			path, labID)
	}
	if err != nil {
		return nil, fmt.Errorf("lendo %s: %w", path, err)
	}

	var c labspec.Checks
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("lendo %s: %w", path, err)
	}
	if c.ID != labID {
		return nil, fmt.Errorf("este terminal é do lab %q, não de %q", c.ID, labID)
	}
	return &c, nil
}

// Run executa um comando do lab.yaml (validation.command ou
// recovery.reset_command) exatamente como a CLI do host faria via
// docker exec: `sh -c`, no diretório /app quando existir, saída
// combinada e exit code.
func Run(command string) (exitCode int, output string, err error) {
	cmd := exec.Command("sh", "-c", command)
	if st, statErr := os.Stat("/app"); statErr == nil && st.IsDir() {
		cmd.Dir = "/app"
	}
	out, runErr := cmd.CombinedOutput()
	var exitErr *exec.ExitError
	switch {
	case runErr == nil:
		return 0, string(out), nil
	case errors.As(runErr, &exitErr):
		return exitErr.ExitCode(), string(out), nil
	default:
		return 0, string(out), fmt.Errorf("executando comando: %w", runErr)
	}
}
