package tabuleiro

import "fmt"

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
