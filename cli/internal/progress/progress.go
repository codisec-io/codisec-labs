// Package progress guarda o que o aluno já fez num lab:
//
//   - passos validados: marcadores DENTRO do container
//     (/var/lib/codisec/validado-<task>), gravados por `codisec lab
//     validate` quando o passo passa — seja ele rodado no host (via
//     docker exec) ou dentro do lab. Somem com o container, como todo o
//     resto do estado do lab.
//   - pistas já reveladas: no host, em ~/.codisec/pistas.json — o texto
//     das pistas nunca entra no container.
package progress

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// MarkerDir é onde os marcadores de passo validado ficam no container.
const MarkerDir = "/var/lib/codisec"

const markerPrefix = "validado-"

// MarkCommand é o comando (sh) que registra um passo como validado.
func MarkCommand(taskID string) string {
	return fmt.Sprintf("mkdir -p %s && touch %s/%s%s", MarkerDir, MarkerDir, markerPrefix, taskID)
}

// ListCommand lista os marcadores de passos validados (um por linha).
const ListCommand = "ls -1 " + MarkerDir + " 2>/dev/null || true"

// ClearCommand apaga os marcadores — usado pelo reset dentro do lab.
const ClearCommand = "rm -f " + MarkerDir + "/" + markerPrefix + "*"

// ParseValidated converte a saída de ListCommand no conjunto de ids.
func ParseValidated(out string) map[string]bool {
	done := map[string]bool{}
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, markerPrefix) {
			done[strings.TrimPrefix(line, markerPrefix)] = true
		}
	}
	return done
}

// HintState é o conteúdo de ~/.codisec/pistas.json:
// lab → passo → quantos níveis de pista já foram mostrados.
type HintState map[string]map[string]int

// hintFile pode ser trocado nos testes.
var hintFile = func() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("descobrindo diretório home: %w", err)
	}
	return filepath.Join(home, ".codisec", "pistas.json"), nil
}

// LoadHints lê o estado das pistas (vazio se o arquivo não existir).
func LoadHints() (HintState, error) {
	path, err := hintFile()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return HintState{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("lendo %s: %w", path, err)
	}
	st := HintState{}
	if err := json.Unmarshal(data, &st); err != nil {
		return nil, fmt.Errorf("lendo %s: %w", path, err)
	}
	return st, nil
}

// Save grava o estado das pistas.
func (st HintState) Save() error {
	path, err := hintFile()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("criando %s: %w", filepath.Dir(path), err)
	}
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

// Shown diz quantos níveis já foram mostrados.
func (st HintState) Shown(labID, taskID string) int {
	return st[labID][taskID]
}

// SetShown registra quantos níveis já foram mostrados.
func (st HintState) SetShown(labID, taskID string, n int) {
	if st[labID] == nil {
		st[labID] = map[string]int{}
	}
	st[labID][taskID] = n
}
