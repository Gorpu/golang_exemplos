package main

import "fmt"

//Valores e tipos

func main() {
	//"Para declarar uma vaiavel
	// ultilizamos o :=  (chamado de gopher) em homenagem ao moscote
	// da linguagem, como no exemplo a baixo"
	funcao := Exemplo
	funcao()
}
func Exemplo() {
	//"Abaixo temos um valores que podem dar tiferente retornos
	// durante a operação como um bool, int, double etc"
	valorBool := 4 <= 10
	var valorSum = 4 + 10.0

	fmt.Printf(
		`
		o retorno de valorBool é %v ou seja seu tipo é %T
		o retorno de valorSum é %v ou seja seu tipo é %T
		`,
		valorBool, valorBool, valorSum, valorSum)
}
