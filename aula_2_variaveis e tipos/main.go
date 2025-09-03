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

	valor := 10

	//Para atribuir um novo valor usamos o sinal de "="
	valor = 50

	//"Ultilize o capactere t para pegar o tipo da variavel"
	fmt.Printf("o tipo %v acima é %T", valor, valor)
}
