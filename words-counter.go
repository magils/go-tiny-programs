package main

import (
	"fmt"
	"os"
	"strings"
)

func CountChars(sentence string, countSpaces bool) int {
	if countSpaces {
		return len(sentence)
	}
	return len(strings.ReplaceAll(sentence, " ", ""))
}

func CountWords(sentence string) int {
	words := strings.Fields(sentence)
	return len(words)
}

func CountWordsFrequency(sentence string, caseInsensitive bool) map[string]int {
	if caseInsensitive {
		sentence = strings.ToLower(sentence)
	}

	words := strings.Fields(sentence)
	count := map[string]int{}

	for _, word := range words {
		count[word]++
	}

	return count
}

func ProcessCountWordsFrequency(sentence string, caseInsensitive bool) {
	words := CountWordsFrequency(sentence, caseInsensitive)

	for word, count := range words {
		fmt.Println(word, count)
	}
}

func ShowUsage() {
	fmt.Println("Usage:")
	fmt.Println("   -c  \"sentence\"   Count characters in a sentence. Include word spaces.")
	fmt.Println("   -ct \"sentence\"   Count characters in a sentence. Do not include word spaces.")
	fmt.Println("   -w  \"sentence\"   Count words in a sentence.")
	fmt.Println("   -f  \"sentence\"   Count word frequency in a sentence. Words are treated case-insensitive.")
	fmt.Println("   -fs \"sentence\"   Count word frequency in a sentence. Words are treated case-sensitive.")
}
func main() {
	cmdArgs := os.Args

	if len(cmdArgs) < 3 {
		fmt.Println("Error: Missing required argument: \"sentence\"")
		ShowUsage()
		os.Exit(1)
	}

	option := cmdArgs[1]
	sentence := cmdArgs[2]

	switch option {
	case "-c":
		fmt.Println(CountChars(sentence, true))
	case "-ct":
		fmt.Println(CountChars(sentence, false))
		break
	case "-w":
		fmt.Println(CountWords(sentence))
	case "-f":
		ProcessCountWordsFrequency(sentence, true)
	case "-fs":
		ProcessCountWordsFrequency(sentence, false)
	default:
		ShowUsage()
	}
}
