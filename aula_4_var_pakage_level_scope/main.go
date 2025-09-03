package main

import "fmt"

//"O var é usado no scopo de nivel de pacote,
// onde se voce quiser declarar uma variavel fora
//do escopo de uma funçao, sua variavel estará a nivel de pacote "
var num2 int
func main() {

	num1 := 10
	num2 = 2
	soma := fmt.Sprintf("A soma de %v + %v = %v", num1, num2, num1+num2)
	fmt.Print(soma)
}
func Exemplo(x int, y int) {

}
