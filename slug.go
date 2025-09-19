package randomslugs

import (
	"math/rand"
)

type Case int

const (
	Kebab Case = iota
	Camel
	Title
	Lower
	Sentence
)

func GenerateSlug(numWords int, format Case, categories map[PartOfSpeech][]string) string {
	if numWords < 0 {
		numWords = 3
	}

	parts := getDefaultPartsOfSpeech(numWords)

	var words []string

	for _, pos := range parts {
		candidates := getWordsByCategory(pos, categories[pos])
		if len(candidates) == 0 {
			continue
		}
		choice := candidates[rand.Intn(len(candidates))]
		words = append(words, choice)
	}

	return formatter(words, format)
}

func TotalUniqueSlugs(numWords int, categories map[PartOfSpeech][]string) int {
	if numWords == 0 {
		numWords = 3
	}
	parts := getDefaultPartsOfSpeech(numWords)

	counts := map[PartOfSpeech]int{
		Adjective: len(getWordsByCategory(Adjective, categories[Adjective])),
		Noun:      len(getWordsByCategory(Noun, categories[Noun])),
	}

	total := 1
	for _, pos := range parts {
		total *= counts[pos]
	}
	return total
}

func GenerateUniqueSlug(
	numWords int,
	format Case,
	categories map[PartOfSpeech][]string,
	used []string,
) string {
	if numWords <= 0 {
		numWords = 3
	}

	usedSet := make(map[string]struct{}, len(used))
	for _, u := range used {
		usedSet[u] = struct{}{}
	}

	maxUnique := TotalUniqueSlugs(numWords, categories)
	if len(usedSet) >= maxUnique {
		return "" // no unique slug possible
	}

	// Retry until we find a new one
	for {
		slug := GenerateSlug(numWords, format, categories)
		if _, exists := usedSet[slug]; !exists {
			return slug
		}
	}
}
