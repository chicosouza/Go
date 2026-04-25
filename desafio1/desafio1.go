package main

import "fmt"

var grausCelsius float64 = 30.0
var grausKelvin float64	= grausCelsius + 273.15

func main() {
	fmt.Printf("A temperatura em Celsius é: %.2f e em Kelvin é %.2f", grausCelsius, grausKelvin)
}