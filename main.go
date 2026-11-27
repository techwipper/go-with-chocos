package main

import (
	"fmt"
	"os"
	"strings"
)

func readfile(fileName string) []string {
	content, err := os.ReadFile(fileName)
	if err != nil {
		fmt.Println("unable to read file")
		os.Exit(1)
	}
	lines := strings.Split(string(content), "\n")
	return lines
}

func getStartPos(char byte) int {
	startPosition := (int(char)-32)*9 + 1
	return startPosition
}

func getchar(char byte, banner []string) []string {
	start := getStartPos(char)
	if start+8 > len(banner) {
		fmt.Println("character does not exist in banner file")
		return nil
	}
	return banner[start : start+8]
}

func printWords(words string, banner []string) {
	var chars [][]string
	for i := 0; i < len(words); i++ {
		chars = append(chars, getchar(words[i], banner))
	}

	for row := range 8 {
		for _, c := range chars {
			fmt.Print(c[row])
		}
		fmt.Println()
	}

}

func main() {
	if len(os.Args) < 3 {
		fmt.Println("usage: go run . <banner file> <input string>")
		os.Exit(1)
	}
	bannerFile := readfile(os.Args[1])
	// fmt.Print(bannerFile)
	words := os.Args[2]
	printWords(words, bannerFile)

}
