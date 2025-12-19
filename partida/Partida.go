package partida

import (
	"JogoVelha/jogador"
	"fmt"
)

// FazerJogada executa uma jogada completa de um jogador.
// Solicita ao jogador que escolha uma linha e coluna válidas,
// validando se a posição está disponível. Após a jogada,
// marca a posição no tabuleiro com o símbolo do jogador (X ou O)
// e verifica se houve vitória.
// Retorna o símbolo do vencedor ("X" ou "O") ou string vazia se não houver vitória.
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

// validaOpcoes verifica se o valor informado é uma posição válida do tabuleiro.
// Retorna true se o valor for 0, 1 ou 2. Caso contrário, retorna false.
func validaOpcoes(o int) bool {
	if o == 0 || o == 1 || o == 2 {
		return true
	}

	return false
}

// validarPosicaoEscolhida verifica se uma posição do tabuleiro está disponível.
// Retorna true se a posição contém um espaço em branco " " (vazia).
// Retorna false se a posição já foi preenchida por X ou O.
func validarPosicaoEscolhida(p string) bool {
	return p == " "
}

// verificarVitoria verifica se há um vencedor no tabuleiro atual.
// Chama as funções de verificação de linha, coluna e diagonal.
// Retorna o símbolo do vencedor ("X" ou "O") se houver vitória,
// ou string vazia "" se o jogo deve continuar.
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

// verificaLinha verifica se há vitória em alguma das três linhas horizontais.
// Percorre cada linha e verifica se os três elementos são iguais e não vazios.
// Retorna (true, símbolo) se encontrar vitória, ou (false, "") caso contrário.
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

// verificaColuna verifica se há vitória em alguma das três colunas verticais.
// Percorre cada coluna e verifica se os três elementos são iguais e não vazios.
// Retorna (true, símbolo) se encontrar vitória, ou (false, "") caso contrário.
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

// verificaDiagonal verifica se há vitória em alguma das duas diagonais.
// Verifica a diagonal principal ([0][0], [1][1], [2][2]) e
// a diagonal secundária ([0][2], [1][1], [2][0]).
// Retorna (true, símbolo) se encontrar vitória, ou (false, "") caso contrário.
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
