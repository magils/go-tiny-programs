package main

import (
	"fmt"
	"math"
	"math/rand/v2"
	"strings"
)

const OPENING_SENTENCE = "Lorem ipsum dolor sit amet, consectetur adipiscing elit."
const VOCABULARY = `
   a ac accumsan ad adipiscing aenean aliqua aliquam aliquet amet ante aptent
    arcu at auctor augue bibendum blandit commodo condimentum congue consectetur
    consequat convallis cras cum curabitur cursus dapibus diam dictum dignissim
    dolor donec dui duis egestas eget eiusmod eleifend elementum elit enim erat
    eros est et etiam eu euismod ex facilisis fames faucibus felis fermentum
    feugiat fringilla fusce gravida habitant hendrerit iaculis id imperdiet in
    integer interdum ipsum justo labore lacinia lacus laoreet lectus leo libero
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

func GenerateWords(count int, randomWords bool) ([]string, error) {

	if err := ValidateCount(count); err != nil {
		return []string{}, nil
	}

	vocabularyWords := strings.Fields(VOCABULARY)
	words := append(strings.Fields(OPENING_SENTENCE), RandomizeWords(vocabularyWords)...)

	if randomWords {
		words = RandomizeWords(words)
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

	return pickedWords, nil
}

func main() {
	// Quick Tests
	w, _ := GenerateWords(178, false)
	fmt.Println(w, len(w))

	w, _ = GenerateWords(20, true)
	fmt.Println(w, len(w))

}
