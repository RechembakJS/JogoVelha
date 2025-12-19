# Jogo da Velha em Go

Um jogo da velha (Tic-Tac-Toe) desenvolvido em Go para terminal, criado como projeto de estudo da linguagem.

## Sobre o Projeto

Este projeto foi desenvolvido com o objetivo de aprender os fundamentos da linguagem Go, incluindo:

- Organização de código em pacotes
- Structs e tipos personalizados
- Funções com múltiplos retornos
- Ponteiros
- Arrays e matrizes
- Loops e condicionais
- Entrada/saída no terminal

## Estrutura do Projeto

```
JogoVelha/
├── go.mod              # Módulo Go
├── Velha.go            # Arquivo principal (main)
├── jogador/
│   └── jogador.go      # Pacote para gerenciar jogadores
├── tabuleiro/
│   └── Tabuleiro.go    # Pacote para desenhar o tabuleiro
└── jogo/               # Pacote para lógica do jogo (em desenvolvimento)
```

## Pacotes

### `main` (Velha.go)
Ponto de entrada do programa. Controla o fluxo principal do jogo:
- Inicializa os jogadores
- Gerencia o loop de jogadas
- Valida entradas do usuário

### `jogador`
Gerencia os dados dos jogadores:
- `Jogador` - struct com nome e símbolo (X ou O)
- `NomeJogadores()` - coleta os nomes dos jogadores
- `OpcaoJogador()` - retorna "X" ou "O" baseado no jogador

### `tabuleiro`
Responsável pela exibição visual:
- `DesenhaTabuleiro()` - renderiza o tabuleiro no terminal com caracteres Unicode

## Como Executar

### Pré-requisitos
- Go 1.16 ou superior instalado

### Executando o jogo

```bash
# Clone ou navegue até o diretório do projeto
cd JogoVelha

# Execute o jogo
go run Velha.go
```

## Como Jogar

1. O jogo solicita o nome do **Jogador 1**
2. O Jogador 1 escolhe se quer jogar com **X** ou **O**
3. O **Jogador 2** informa seu nome (automaticamente recebe o símbolo oposto)
4. O tabuleiro é exibido com coordenadas:
   - **L** = Linha (0, 1, 2)
   - **C** = Coluna (0, 1, 2)
5. Cada jogador escolhe uma **linha** e uma **coluna** para fazer sua jogada
6. Os jogadores alternam turnos até haver um vencedor ou empate

### Exemplo do Tabuleiro

```
╔═══╦════════════╗
║ # ║  0 │ 1 │ 2 ║ C
╠═══╬════════════╝
║ 0 ║  X │ O │  
╠═══╣ ───┼───┼───
║ 1 ║    │ X │  
╠═══╣ ───┼───┼───
║ 2 ║  O │   │ X
╚═══╝
  L
```

## Funcionalidades

- [x] Cadastro de jogadores
- [x] Escolha de símbolo (X ou O)
- [x] Tabuleiro visual com caracteres Unicode
- [x] Validação de entrada (0, 1 ou 2)
- [x] Validação de posição ocupada
- [x] Alternância de turnos
- [x] Verificação de vitória
- [x] Verificação de empate
- [x] Encerramento do jogo

## Conceitos de Go Aplicados

| Conceito | Exemplo no Projeto |
|----------|-------------------|
| Pacotes | `package jogador`, `package tabuleiro` |
| Structs | `type Jogador struct { Nome string; JogaComX bool }` |
| Retorno múltiplo | `func NomeJogadores() (Jogador, Jogador)` |
| Ponteiros | `func fazerJogada(j jogador.Jogador, tabuleiro *[3][3]string)` |
| Arrays | `var tabuleiro [3][3]string` |
| Loops | `for { }`, `for i := 0; i < 3; i++` |
| Visibilidade | Maiúscula = público, minúscula = privado |

## Autor

Projeto desenvolvido como exercício de aprendizado em Go.

## Licença

Este projeto é livre para uso educacional.

