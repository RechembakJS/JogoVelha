package partida

import (
	"JogoVelha/jogador"
	"fmt"
)

func FazerJogada(j jogador.Jogador, tabuleiro *[3][3]string) string {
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
	return verificarVitoria(tabuleiro)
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

func verificarVitoria(tabuleiro *[3][3]string) string {
	var resultado bool
	var opcao string

	resultado, opcao = verificaLinha(tabuleiro)
	if resultado {
		return opcao
	}

	resultado, opcao = verificaColuna(tabuleiro)
	if resultado {
		return opcao
	}

	resultado, opcao = verificaDiagonal(tabuleiro)
	if resultado {
		return opcao
	}
	return ""
}

func verificaLinha(tabuleiro *[3][3]string) (bool, string) {
	for x := 0; x <= 2; x++ {
		if tabuleiro[x][0] == tabuleiro[x][1] &&
			tabuleiro[x][0] == tabuleiro[x][2] &&
			tabuleiro[x][0] != " " {
			return true, tabuleiro[x][0]
		}
	}

	return false, ""
}

func verificaColuna(tabuleiro *[3][3]string) (bool, string) {
	for y := 0; y <= 2; y++ {
		if tabuleiro[0][y] == tabuleiro[1][y] &&
			tabuleiro[0][y] == tabuleiro[2][y] &&
			tabuleiro[0][y] != " " {
			return true, tabuleiro[0][y]
		}
	}

	return false, ""
}

func verificaDiagonal(tabuleiro *[3][3]string) (bool, string) {
	if tabuleiro[0][0] == tabuleiro[1][1] &&
		tabuleiro[0][0] == tabuleiro[2][2] &&
		tabuleiro[0][0] != " " {
		return true, tabuleiro[0][0]
	}

	if tabuleiro[0][2] == tabuleiro[1][1] &&
		tabuleiro[0][2] == tabuleiro[2][0] &&
		tabuleiro[0][2] != " " {
		return true, tabuleiro[0][2]
	}

	return false, ""
}
