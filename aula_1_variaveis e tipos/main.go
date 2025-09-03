package main

import "fmt"

//Valores e tipos

func main() {
	ContarBites()
	ContarErros()
}
func ContarErros() {
	//Alguns métodos de funções podem retornar mais de um valor
	//e voce deve informar quais valores voce vai querer usar
	//o caso o package 'fmt.Println' que pode retornar mais de
	//um tipo de valor caso não queira usar, use o '_'
	valor, _ := fmt.Println()
	fmt.Println(valor)
}

func ContarBites() {
	_, valor := fmt.Println()
	fmt.Println(valor)
}
