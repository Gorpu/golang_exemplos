package main

import "fmt"

type tipo int

var x tipo
var y int

func main() {

	fmt.Printf(`
	x => Valor: (%v)
	x => Tipo: (%T)`, x, x)
	x = 42
	y = int(x)
	fmt.Printf("x => Novo Valor (%v)", x)
	fmt.Printf(`
	y => Valor: (%v)
	y => Tipo: (%T)`, y, y)
}
