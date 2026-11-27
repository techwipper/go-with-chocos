package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Usage: go run . [string]")
		return
	}

	input := strings.ReplaceAll(os.Args[1], "\\n", "\n")
	if input == "" {
		return
	}
	words := strings.Split(input, "\n")

	bannerFile, _ := os.ReadFile("standard.txt")
	banner := strings.Split(string(bannerFile), "\n")

	for _, word := range words {
		if word == "" {
			fmt.Println()
			continue
		}
		for i := 0; i < 8; i++ {
			for _, char := range word {
				if char < 32 || char > 126 {
					continue
				}
				index := 1 + (int((char)-32) * 9) + i
				fmt.Print(banner[index])
			}
			fmt.Println()
		}
	}
}
