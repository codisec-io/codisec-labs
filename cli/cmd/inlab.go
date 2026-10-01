package cmd

import (
	"fmt"
	"strings"
)

// errDentroDoLab explica por que um comando que depende da máquina do
// aluno (start, stop, hint) não roda dentro do terminal do lab: lá não há
// Docker do host, o container não consegue recriar a si mesmo, e as
// pistas ficam só na CLI do host.
func errDentroDoLab(subcmd string, args ...string) error {
	return fmt.Errorf(
		"você está dentro do terminal do lab — `codisec lab %s` precisa rodar no terminal da sua máquina.\n"+
			"Abra outro terminal (fora do lab) e rode: codisec lab %s %s", subcmd, subcmd, strings.Join(args, " "))
}
