package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	file, err := os.Open("urls/urls.txt")
	if err != nil {
		fmt.Println("Error opening the file,", err)
		return
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)

	counter := 0

	for scanner.Scan() {
		url := scanner.Text()
		counter++
		fmt.Println(url)
	}
	fmt.Println("===================")
	fmt.Println("Total URLs found:", counter)
	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading file,", err)
	}

}
