package main

import (
	"fmt"
)

func main() {
	var A int
	var B int

	fmt.Scan(&A)
	fmt.Scan(&B)

	if A > B {
		fmt.Println("A é maior")
	} else if B > A {
		fmt.Println("B é maior")
	} else {
		fmt.Println("A e B são iguais")
	}
}
