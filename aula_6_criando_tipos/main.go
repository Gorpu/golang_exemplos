package main

import "fmt"

//"O tipo hotdog foi criado que tem como tipo subjacente (int)"
type hotdog int

//"b recebe é declada com o valor de hotdog"
var b hotdog

func main() {
	//"Ao printarmos o tipo do valor por exemplo ele sera chamado de
	// hotdog ou seja operaçõesmatematicas com esse tipo só permitirao
	// de hotdog para hotdog não com int"
	fmt.Printf("o tipo de b(%v) é %T\n", b, b)
	c := int(b)
	fmt.Printf("o tipo de c(%v) é %T\n", c, c)

	g := fmt.Sprint(b + b)
	fmt.Printf("o tipo de g(%v) é %T\n", g, g)
}

