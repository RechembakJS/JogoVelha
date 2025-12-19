package tabuleiro

import "fmt"

// DesenhaTabuleiro exibe o tabuleiro do jogo no terminal.
// Recebe uma matriz 3x3 de strings representando as posições do tabuleiro
// e imprime uma representação visual com bordas decorativas,
// incluindo os índices de linha (L) e coluna (C) para orientação do jogador.
func DesenhaTabuleiro(p [3][3]string) {
	fmt.Println("")
	fmt.Println("╔═══╦════════════╗")
	fmt.Println("║ # ║  0 │ 1 │ 2 ║ C")
	fmt.Println("╠═══╬════════════╝ ")
	fmt.Println("║ 0 ║ ", p[0][0], "│", p[0][1], "│", p[0][2])
	fmt.Println("╠═══╣ ───┼───┼───")
	fmt.Println("║ 1 ║ ", p[1][0], "│", p[1][1], "│", p[1][2])
	fmt.Println("╠═══╣ ───┼───┼───")
	fmt.Println("║ 2 ║ ", p[2][0], "│", p[2][1], "│", p[2][2])
	fmt.Println("╚═══╝")
	fmt.Println("  L ")
	fmt.Println("")
}

// IniciaTabuleiroVazio cria e retorna um tabuleiro vazio.
// Inicializa uma matriz 3x3 onde todas as posições contêm
// um espaço em branco " ", indicando que estão disponíveis para jogada.
func IniciaTabuleiroVazio() [3][3]string {
	var p [3][3]string

	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			p[i][j] = " "
		}
	}

	return p
}
