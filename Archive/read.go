package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type name struct {
	fname string
	lname string
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Enter the name of the text file: ")
	fileNameRaw, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Error reading file name:", err)
		return
	}
	fileName := strings.TrimSpace(fileNameRaw)

	file, err := os.Open(fileName)
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()

	var names []name
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		parts := strings.Fields(line)
		if len(parts) < 2 {
			continue
		}

		person := name{
			fname: parts[0],
			lname: parts[1],
		}
		names = append(names, person)
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	for _, person := range names {
		fmt.Println(person.fname, person.lname)
	}
}
