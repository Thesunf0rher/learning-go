package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	// Создаём срез целых чисел длиной 3 до входа в цикл
	slice := make([]int, 3)
	reader := bufio.NewReader(os.Stdin)
	count := 0

	for {
		fmt.Print("Enter an integer (or X to exit): ")
		line, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Error reading input:", err)
			return
		}

		text := strings.TrimSpace(line)
		if strings.EqualFold(text, "X") {
			break
		}

		num, err := strconv.Atoi(text)
		if err != nil {
			fmt.Println("Invalid input. Please enter an integer or X.")
			continue
		}

		if count < 3 {
			slice[count] = num
			count++
			current := slice[:count]
			sort.Ints(current)
			fmt.Println(current)
		} else {
			slice = append(slice, num)
			sort.Ints(slice)
			fmt.Println(slice)
		}
	}
}
