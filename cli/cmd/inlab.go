package cmd

import "fmt"

// errDentroDoLab explica por que um comando que mexe no Docker (start,
// stop) não roda dentro do terminal do lab: lá não há Docker do host, e
// o container não consegue recriar a si mesmo.
func errDentroDoLab(subcmd, id string) error {
	return fmt.Errorf(
		"você está dentro do terminal do lab — `codisec lab %s` precisa rodar no terminal da sua máquina.\n"+
			"Abra outro terminal (fora do lab) e rode: codisec lab %s %s", subcmd, subcmd, id)
}
