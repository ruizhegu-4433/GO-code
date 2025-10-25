package main

import (
	"fmt"
)

func add(a int, b int) (int, int) {
	var c int
	c = a + b
	return c, a
}
func main() {
	var s int
	s = 100
	fmt.Println("Hello, World!", s)
	var bi = 300
	s = bi
	const a = 100
	for i := 0; i < a; i++ {
		fmt.Println(i)

	}
	result1, result2 := add(12, 23)
	fmt.Println(result1, result2)

}
