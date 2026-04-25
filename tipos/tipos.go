package main

import "fmt"

func main() {
	var nome string = "Chico"
	var idade = 30
	var altura float64 = 1.75
	var isStudent bool = false

	fmt.Println("O", nome, "tem", idade, "anos, altura de", altura, "metros e é estudando?", isStudent)
	fmt.Printf("O %s tem %d anos, altura de %.2f metros e é estudante? %t", nome, idade, altura, isStudent)
}
