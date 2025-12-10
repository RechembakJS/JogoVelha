package main

import (
	"JogoVelha/jogador"
	"JogoVelha/tabuleiro"
	"fmt"
)

func main() {
	var jogador1, jogador2 = jogador.NomeJogadores()
	fmt.Println(jogador1)
	fmt.Println(jogador2)

	posicoesTabuleiro := iniciaTabuleiroVazio()
	tabuleiro.DesenhaTabuleiro(posicoesTabuleiro)

	for {
		fazerJogada(jogador1, &posicoesTabuleiro)
		tabuleiro.DesenhaTabuleiro(posicoesTabuleiro)

		fazerJogada(jogador2, &posicoesTabuleiro)
		tabuleiro.DesenhaTabuleiro(posicoesTabuleiro)
	}

}

func iniciaTabuleiroVazio() [3][3]string {
	var p [3][3]string

	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			p[i][j] = " "
		}
	}

	return p
}

func validaOpcoes(o int) bool {
	if o == 0 || o == 1 || o == 2 {
		return true
	}

	return false
}

func validarPosicaoEscolhida(p string) bool {
	return p == " "
}

func fazerJogada(j jogador.Jogador, tabuleiro *[3][3]string) {
	var linha, coluna int
	for {
		for {
			fmt.Print(j.Nome, ", escolha o número de uma linha: ")
			fmt.Scanln(&linha)

			if !validaOpcoes(linha) {
				fmt.Println("A opção selecionada não é válida, tente novamente.")
			} else {
				break
			}
		}
		for {
			fmt.Print(j.Nome, ", agora escolha o número de uma coluna: ")
			fmt.Scanln(&coluna)

			if !validaOpcoes(coluna) {
				fmt.Println("A opção selecionada não é válida, tente novamente.")
			} else {
				break
			}
		}

		if !validarPosicaoEscolhida(tabuleiro[linha][coluna]) {
			fmt.Println("A posição escolhida já foi preenchida!")
		} else {
			break
		}
	}

	tabuleiro[linha][coluna] = jogador.OpcaoJogador(j.JogaComX)
}
