package jogador

import (
	"fmt"
)

// Jogador representa um participante do jogo da velha.
// Contém o nome do jogador e se ele joga com o símbolo X.
type Jogador struct {
	Nome     string
	JogaComX bool
}

// NomeJogadores solicita os nomes e preferências dos dois jogadores via terminal.
// Exibe uma mensagem de boas-vindas, pergunta o nome de cada jogador e
// permite que o primeiro jogador escolha se deseja jogar com X ou O.
// O segundo jogador automaticamente recebe o símbolo oposto.
// Retorna dois Jogador: o primeiro e o segundo jogador configurados.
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

// OpcaoJogador retorna o símbolo do jogador baseado na sua escolha.
// Se jogaComX for true, retorna "X". Caso contrário, retorna "O".
func OpcaoJogador(jogaComX bool) string {
	if jogaComX {
		return "X"
	}

	return "O"
}
