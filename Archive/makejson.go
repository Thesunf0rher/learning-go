package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Enter a name: ")
	nameRaw, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Error reading name:", err)
		return
	}
	name := strings.TrimSpace(nameRaw)

	fmt.Print("Enter an address: ")
	addressRaw, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Error reading address:", err)
		return
	}
	address := strings.TrimSpace(addressRaw)

	data := map[string]string{
		"name":    name,
		"address": address,
	}

	jsonBytes, err := json.Marshal(data)
	if err != nil {
		fmt.Println("Error marshaling to JSON:", err)
		return
	}

	fmt.Println(string(jsonBytes))
}
