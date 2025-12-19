package tela

import (
	"os"
	"os/exec"
	"runtime"
)

// LimparTela limpa o terminal de forma multiplataforma.
// Detecta o sistema operacional em uso e executa o comando
// apropriado: "cls" para Windows ou "clear" para Linux/Mac.
// Utiliza os pacotes os/exec e runtime para execução.
func LimparTela() {
	var cmd *exec.Cmd

	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/c", "cls")
	} else {
		cmd = exec.Command("clear")
	}

	cmd.Stdout = os.Stdout
	cmd.Run()
}
