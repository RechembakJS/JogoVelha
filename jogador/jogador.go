package jogador

import (
	"fmt"
)

type Jogador struct {
	Nome     string
	JogaComX bool
}

func NomeJogadores() (Jogador, Jogador) {
	var nome = "Jogador1"
	var escolha string
	fmt.Println("╔════════════════════════════════════════════════════════════╗")
	fmt.Println("║                 Bem-vindo ao jogo da velha                 ║")
	fmt.Println("╚════════════════════════════════════════════════════════════╝")
	fmt.Println("")
	fmt.Print("# Jogador número 1, digite seu nome: ")
	fmt.Scanln(&nome)
	fmt.Print("# Deseja jogar com X (S/N)? ")
	fmt.Scanln(&escolha)

	jogaComX := (escolha == "s" || escolha == "S")
	jogadorUm := Jogador{nome, jogaComX}

	fmt.Println("")
	fmt.Println("╔════════════════════════════════════════════════════════════╗")
	fmt.Println(" ", jogadorUm.Nome, ", você joga com ", OpcaoJogador(jogadorUm.JogaComX))
	fmt.Println("╚════════════════════════════════════════════════════════════╝")
	nome = "Jogador2"
	fmt.Println()
	fmt.Print("# Jogador número 2, digite seu nome: ")
	fmt.Scanln(&nome)

	jogadorDois := Jogador{nome, !jogaComX}
	fmt.Println("╔════════════════════════════════════════════════════════════╗")
	fmt.Println(" ", jogadorDois.Nome, ", você joga com ", OpcaoJogador(jogadorDois.JogaComX))
	fmt.Println("╚════════════════════════════════════════════════════════════╝")

	return jogadorUm, jogadorDois
}

func OpcaoJogador(jogaComX bool) string {
	if jogaComX {
		return "X"
	}

	return "O"
}
