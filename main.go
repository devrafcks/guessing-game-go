package main

import (
	"bufio"
	"fmt"
	"math"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	rand.Seed(time.Now().UnixNano())
	numeroSorteado := rand.Intn(101) 
	scanner := bufio.NewScanner(os.Stdin)
	tentativas := 10
	pontuacao := 1000.0 

	fmt.Println("------ JOGO DA ADIVINHAÇÃO ------")
	fmt.Println("Tente adivinhar o número entre 0 e 100.")
	fmt.Println("Você tem 10 tentativas.")
	fmt.Println("----------------------------------")


	for i := 1; i <= tentativas; i++ {
		fmt.Printf("\n[%d/%d] Digite seu palpite: ", i, tentativas)
		scanner.Scan()
		input := strings.TrimSpace(scanner.Text())

		tentativa, err := strconv.Atoi(input)
		if err != nil || tentativa < 0 || tentativa > 100 {
			fmt.Println("Entrada inválida. Digite um número entre 0 e 100.")
			continue
		}

		diferenca := math.Abs(float64(tentativa - numeroSorteado))
		pontuacao -= diferenca * 3 

		if tentativa < numeroSorteado {
			fmt.Println("O número é MAIOR.")
		} else if tentativa > numeroSorteado {
			fmt.Println("O número é MENOR.")
		} else {
			fmt.Println("\nParabéns! Você acertou o número!")
			fmt.Printf("Número sorteado: %d\n", numeroSorteado)
			fmt.Printf("Tentativas usadas: %d\n", i)
			fmt.Printf("Pontuação final: %.0f pontos\n", math.Max(pontuacao, 0))
			fmt.Println("--------------------------------------------")
			fmt.Println("Fim de jogo. Obrigado por jogar!")
			return
		}
	}

	fmt.Println("\nFim de jogo.")
	fmt.Printf("O número era: %d\n", numeroSorteado)
	fmt.Printf("Pontuação final: %.0f pontos\n", math.Max(pontuacao, 0))
	fmt.Println("--------------------------------------------")
	fmt.Println("Tente novamente e melhore sua pontuação.")
}
