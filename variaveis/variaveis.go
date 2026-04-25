package main

import "fmt"

const ebulicaoF = 212.0

func main() {

	var tempF = ebulicaoF
	var tempC float64 = (tempF - 32) * 5 / 9
	fmt.Println("A temperatura de ebulição da agua em F =", tempF)
	fmt.Println("A temperatura de ebulição da agua em C =", tempC)

	F := 212.0
	C := (F - 32) * 5 / 9

	fmt.Printf("A temperatura de ebulição da agua em F = %f (%T) \n", F, F)
	fmt.Printf("A temperatura de ebulição da agua em C = %f (%T)", C, C)
}
