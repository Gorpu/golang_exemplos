package main

import "fmt"


var title string

func main() {
	title = "CALCULADORA"
	fmt.Print(title)
	num1 := 10
	num2 := 2
	//Passamos o valor num1 e num2 para a função
	Exemplo(num1, num2)

}
func Exemplo(x int, y int) {
	soma := fmt.Sprintf("%v + %v =%v (%T)", x, y, x+y, x+y)
	divisao := fmt.Sprintf("%v / %v = %v (%T)", x, y, x/y, x/y)
	multiplicacao := fmt.Sprintf("%v * %v = %v (%T)", x, y, x*y, x*y)
	subtracao := fmt.Sprintf("%v - %v = %v (%T)", x, y, x-y, x-y)

	fmt.Printf("Operações: \n%v\n%v\n%v\n%s",
		soma,
		divisao,
		multiplicacao,
		subtracao)
}
