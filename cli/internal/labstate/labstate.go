// Package labstate mantém, na máquina do usuário, o lab.json que a CLI
// monta só-leitura dentro do container em /etc/codisec. O catálogo
// continua sendo a fonte única: todo comando que busca o lab no
// catálogo (start, validate, reset) regrava este arquivo, então uma
// mudança publicada no site vale dentro do container sem recriá-lo.
package labstate

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/codisec-io/codisec-labs/cli/internal/labspec"
)

// MountTarget é onde o diretório do lab aparece dentro do container.
const MountTarget = "/etc/codisec"

// FileName é o nome do arquivo dentro do diretório montado.
const FileName = "lab.json"

// Dir é o diretório do host montado em MountTarget — por lab, dentro do
// cache do usuário (~/.cache no Linux, ~/Library/Caches no macOS,
// %LocalAppData% no Windows; todos compartilhados com o Docker Desktop
// por padrão).
func Dir(labID string) (string, error) {
	base, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("descobrindo diretório de cache: %w", err)
	}
	return filepath.Join(base, "codisec", "labs", labID), nil
}

// Write grava as checagens do lab (sem teoria, passos ou pistas) de
// forma atômica: arquivo temporário + rename no mesmo diretório. O
// diretório (não o arquivo) é que é montado, então o container enxerga
// o arquivo novo mesmo com o inode trocado pelo rename.
func Write(lab labspec.Lab) (string, error) {
	dir, err := Dir(lab.ID)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("criando %s: %w", dir, err)
	}

	data, err := json.MarshalIndent(lab.Checks(), "", "  ")
	if err != nil {
		return "", fmt.Errorf("serializando checagens do lab: %w", err)
	}

	tmp, err := os.CreateTemp(dir, ".lab-*.json")
	if err != nil {
		return "", fmt.Errorf("gravando checagens do lab: %w", err)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(append(data, '\n')); err != nil {
		tmp.Close()
		return "", fmt.Errorf("gravando checagens do lab: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return "", fmt.Errorf("gravando checagens do lab: %w", err)
	}
	// CreateTemp cria com 0600; dentro do container o root lê de
	// qualquer jeito, mas deixamos legível como um arquivo comum.
	_ = os.Chmod(tmp.Name(), 0o644)
	if err := os.Rename(tmp.Name(), filepath.Join(dir, FileName)); err != nil {
		return "", fmt.Errorf("gravando checagens do lab: %w", err)
	}
	return dir, nil
}
