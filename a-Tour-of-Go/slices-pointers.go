package main

import "fmt"

func main() {
	names := [4]string{
		"John",
		"Paul",
		"George",
		"Ringo",
	}
	fmt.Println(names)

	a := names[0:2] // john, paul
	b := names[1:3] // paul, george
	fmt.Println(a, b)

	b[0] = "XXX"
	b = append(b, "Yoko")
	fmt.Println(a, b, len(b), cap(b))
	fmt.Println(names, len(names), cap(names))
}
