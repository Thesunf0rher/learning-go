package main

import (
	"fmt"
)

func main() {
	for i := 0; i <= 10; i++ {
		fmt.Println(i)
	}

	n := 1
	for n < 5 {
		n *= 2
		fmt.Printf("%d\n", n)
	}

}
