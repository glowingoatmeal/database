package main

import (
	"database/fileops"
	"fmt"
)

func main() {
	fileHandler, err := fileops.OpenFile("data.txt")
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer fileHandler.Close()

	fmt.Println("Hello")
	d, err := fileops.ReadFile(fileHandler)
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	fmt.Println("Data read from file:", string(d))
	data := runCLient()

	fmt.Println("Data read from input:", string(data))
	err = fileops.WriteFile(fileHandler, data)
	if err != nil {
		fmt.Println("Error writing file:", err)
	}
}

func runCLient() []byte {
	var data []byte
	for {
		var input string
		_, err := fmt.Scan(&input)

		if err != nil {
			fmt.Println("Error reading input:", err)
			continue
		}
		if input == "exit" {
			break
		}
		data = append(data, []byte(input)...)
	}
	return data
}
