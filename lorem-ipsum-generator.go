package main

import (
	"flag"
	"fmt"
	"math"
	"math/rand/v2"
	"strconv"
	"strings"
	"unicode"
)

const OPENING_SENTENCE = "lorem ipsum dolor sit amet, consectetur adipiscing elit"
const VOCABULARY = `
   a ac accumsan ad adipiscing aenean aliqua aliquam aliquet amet ante aptent
    arcu at auctor augue bibendum blandit commodo condimentum congue consectetur
    consequat convallis cras cum curabitur cursus dapibus diam dictum dignissim
    dolor donec dui duis egestas eget eiusmod eleifend elementum elit enim erat
    eros est et etiam eu euismod ex facilisis fames faucibus felis fermentum
    feugiat fringilla fusce gravida habitant hendrerit iaculis id imperdiet in
    insum interdum ipsum justo labore lacinia lacus laoreet lectus leo libero
    ligula lobortis lorem luctus maecenas magna malesuada massa mattis mauris
    maximus metus mi molestie mollis morbi nam nec neque nibh nisi nisl non
    nulla nullam nunc odio orci ornare pellentesque pharetra placerat porta
    posuere praesent pretium proin pulvinar purus quam quis quisque rhoncus
    risus rutrum sagittis sapien scelerisque sed sem semper sit sodales
    sollicitudin suscipit suspendisse tellus tempor tempus tincidunt tortor
    tristique turpis ullamcorper ultrices urna ut varius vehicula vel velit
    vestibulum vitae vivamus viverra volutpat vulputate
`

func ValidateCount(count int) error {
	if count <= 0 {
		return fmt.Errorf("ERROR: Invalid count value. It should be greater than zero.")
	}

	return nil
}

func RandomizeWords(words []string) []string {
	rand.Shuffle(len(words), func(i, j int) {
		words[i], words[j] = words[j], words[i]
	})

	return words
}

func GetRandomNumber(start, end int) int {
	return rand.IntN(end-start) + start
}

func FormatSentence(sentence string) string {
	runes := []rune(sentence)
	runes[0] = unicode.ToUpper(runes[0])

	//Removes the comma from the 'amet' word if startWithLoremIpsum is true
	cleanedWords := strings.Replace(string(runes), ",", "", 1)
	words := strings.Fields(cleanedWords)

	// Add a random comma to make the sentence more realistic
	wordCount := len(words)

	if wordCount > 7 {
		randIndex := GetRandomNumber(3, wordCount-3)
		words[randIndex] = words[randIndex] + ","
	}

	return strings.Join(words, " ") + "."
}

func GenerateWords(count int, startWithLoremIpsum bool) (string, error) {
	if err := ValidateCount(count); err != nil {
		return "", err
	}

	words := RandomizeWords(strings.Fields(VOCABULARY))

	if startWithLoremIpsum {
		words = append(strings.Fields(OPENING_SENTENCE), words...)
	}

	var pickedWords []string

	rotation := 1
	checkpoint := 0

	if count > len(words) {
		e := float64(count) / float64(len(words))
		rotation = int(math.Ceil(e))
	}

	for range rotation {
		batch := min(count, len(words))
		for i := range batch {
			pickedWords = append(pickedWords, words[i])
			checkpoint += 1
		}
		count -= checkpoint
	}

	return strings.Join(pickedWords, " "), nil
}

func GenerateSentence(wordCount int, startWithLoremIpsum bool) (string, error) {
	words, err := GenerateWords(wordCount, startWithLoremIpsum)

	if err != nil {
		return "", err
	}

	sentence := FormatSentence(words)
	return sentence, nil
}

func GenerateSentences(sentencesCount int, startWithLoremIpsum bool) (string, error) {
	if err := ValidateCount(sentencesCount); err != nil {
		return "", err
	}

	sentences := make([]string, 0, sentencesCount)

	genFunc := func() error {
		for i := range sentencesCount {
			randLength := GetRandomNumber(5, 12)
			loremOpening := i == 0 && startWithLoremIpsum
			st, err := GenerateSentence(randLength, loremOpening)

			if err != nil {
				return err
			}

			sentences = append(sentences, st)
		}

		return nil
	}

	if err := genFunc(); err != nil {
		return "", err
	}

	return strings.Join(sentences, " "), nil
}

func GenerateParagraphs(paragraphsCount int, startWithLoremIpsum bool) (string, error) {
	var sentences []string

	for i := range paragraphsCount {
		paragraphSentences := GetRandomNumber(2, 6)
		st, err := GenerateSentences(paragraphSentences, startWithLoremIpsum && i == 0)

		if err != nil {
			return "", err
		}

		sentences = append(sentences, st)
	}

	return strings.Join(sentences, "\n\n"), nil
}

func CallGenerator(args []string, addLoremOpening bool, genFunc func(int, bool) (string, error)) {
	count, err := strconv.Atoi(flag.Args()[0])

	if err != nil {
		fmt.Println("Error: Invalid count value. The value should be a numeric and greater than zero.")
		return
	}

	result, err := genFunc(count, addLoremOpening)

	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(result)
}

func main() {
	generateWords := flag.Bool("words", false, "Generate words. Usage: -words N, where N is the word quantity.")
	generateSentences := flag.Bool("sentences", false, "Generate sentences. Usage: -sentences N, where N is the sentence quantity.")
	generateParagraphs := flag.Bool("paragraphs", false, "Generate paragraphs. Usage: -paragraphs N, where N is the paragraph quantity.")
	addLoremOpening := flag.Bool("lorem-opening", true, "Include classical 'Lorem Ipsum...' opening. Include this option with any of the generators. Usage: -lorem-opening=false.")

	flag.Parse()

	if *generateWords {
		CallGenerator(flag.Args(), *addLoremOpening, GenerateWords)
	} else if *generateSentences {
		CallGenerator(flag.Args(), *addLoremOpening, GenerateSentences)
	} else if *generateParagraphs {
		CallGenerator(flag.Args(), *addLoremOpening, GenerateParagraphs)
	}
}
