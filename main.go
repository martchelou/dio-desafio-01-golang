package main

import "fmt"

func main() {
	var celcius float64
	var kelvin float64

	fmt.Print("Digite a temperatura em Celsius: ")
	fmt.Scan(&celcius)

	kelvin = celcius + 273.15
	fmt.Printf("%.2f graus Celsius equivalem a %.2f graus Kelvin.\n", celcius, kelvin)
}
