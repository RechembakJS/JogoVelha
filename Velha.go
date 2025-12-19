package main

import (
	"JogoVelha/jogador"
	"JogoVelha/partida"
	"JogoVelha/tabuleiro"
	"JogoVelha/tela"
	"fmt"
)

func main() {
	var jogador1, jogador2 = jogador.NomeJogadores()
	var vencedor string
	var jogadas = 0

	posicoesTabuleiro := tabuleiro.IniciaTabuleiroVazio()
	tela.LimparTela()
	tabuleiro.DesenhaTabuleiro(posicoesTabuleiro)

	for {
		vencedor = partida.FazerJogada(jogador1, &posicoesTabuleiro)
		tela.LimparTela()
		tabuleiro.DesenhaTabuleiro(posicoesTabuleiro)
		jogadas++

		if vencedor == jogador.OpcaoJogador(jogador1.JogaComX) {
			fmt.Println("O vencedor é o ", jogador1.Nome)
			break
		}

		if jogadas >= 9 {
			fmt.Println("Ninguém ganhou!")
			break
		}

		vencedor = partida.FazerJogada(jogador2, &posicoesTabuleiro)
		tela.LimparTela()
		tabuleiro.DesenhaTabuleiro(posicoesTabuleiro)
		jogadas++

		if vencedor == jogador.OpcaoJogador(jogador2.JogaComX) {
			fmt.Println("O vencedor é o ", jogador2.Nome)
			break
		}
	}
}
