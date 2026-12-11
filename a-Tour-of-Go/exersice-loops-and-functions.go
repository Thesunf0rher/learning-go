package main

import (
	"fmt"
	"math"
)

func Sqrt(x float64) float64 {
	var z float64 = 1
	var last float64
	var steps int
	for{
		steps += 1
		last = z
		z -= (z*z - x) / (2*z)
		if z == last || steps > 100{
		break
		}
	}
	return z
}

func main() {
	fmt.Println(Sqrt(2))
	fmt.Println(math.Sqrt(2))
}
